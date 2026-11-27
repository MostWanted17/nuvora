package fbhttp

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/mux"

	"nuvora/diskcache"
	"nuvora/library"
	"nuvora/settings"
	"nuvora/storage"
	"nuvora/users"
)

var libPerm = users.Permissions{Create: true, Rename: true, Modify: true, Delete: true, Download: true}

func libSetup(t *testing.T) (string, *storage.Storage, string) {
	t.Helper()
	scope := t.TempDir()
	key := []byte("library-test-key")
	st := scopedUserStorage(t, scope, libPerm, key)
	return scope, st, signToken(t, libPerm, key)
}

func libDo(t *testing.T, st *storage.Storage, token string, fn handleFunc, prefix, method, target string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, target, http.NoBody)
	req.Header.Set("X-Auth", token)
	rec := httptest.NewRecorder()
	handle(fn, prefix, st, &settings.Server{}).ServeHTTP(rec, req)
	return rec
}

// libDoVars runs a handler that reads gorilla/mux path variables.
func libDoVars(t *testing.T, st *storage.Storage, token string, fn handleFunc, method, target string, vars map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, target, http.NoBody)
	req.Header.Set("X-Auth", token)
	req = mux.SetURLVars(req, vars)
	rec := httptest.NewRecorder()
	handle(fn, "", st, &settings.Server{}).ServeHTTP(rec, req)
	return rec
}

func libWriteFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestDeleteMovesToTrashAndRestore(t *testing.T) {
	scope, st, token := libSetup(t)
	libWriteFile(t, filepath.Join(scope, "docs", "a.txt"), "hello")

	rec := libDo(t, st, token, resourceDeleteHandler(diskcache.NewNoOp()), "", http.MethodDelete, "/docs/a.txt")
	if rec.Code != http.StatusNoContent {
		t.Fatalf("delete: got %d %s", rec.Code, rec.Body.String())
	}
	if _, err := os.Stat(filepath.Join(scope, "docs", "a.txt")); !os.IsNotExist(err) {
		t.Fatalf("file should have left its folder, stat err=%v", err)
	}

	rec = libDo(t, st, token, trashListHandler, "", http.MethodGet, "/api/trash")
	var items []library.TrashItem
	if err := json.Unmarshal(rec.Body.Bytes(), &items); err != nil || len(items) != 1 {
		t.Fatalf("trash list: %d items, err=%v body=%s", len(items), err, rec.Body.String())
	}
	if items[0].OriginalPath != "/docs/a.txt" || items[0].Size != 5 {
		t.Fatalf("unexpected trash item %+v", items[0])
	}
	if _, err := os.Stat(filepath.Join(scope, library.TrashDirName, items[0].ID)); err != nil {
		t.Fatalf("trashed file missing on disk: %v", err)
	}

	// A new file now occupies the original path: restore must not overwrite it.
	libWriteFile(t, filepath.Join(scope, "docs", "a.txt"), "new")
	rec = libDoVars(t, st, token, trashRestoreHandler, http.MethodPost, "/api/trash/x/restore", map[string]string{"id": items[0].ID})
	if rec.Code != http.StatusOK {
		t.Fatalf("restore: got %d %s", rec.Code, rec.Body.String())
	}
	got, err := os.ReadFile(filepath.Join(scope, "docs", "a (restaurado).txt"))
	if err != nil || string(got) != "hello" {
		t.Fatalf("restored content = %q, err=%v", got, err)
	}
	if kept, _ := os.ReadFile(filepath.Join(scope, "docs", "a.txt")); string(kept) != "new" {
		t.Fatalf("existing file was overwritten: %q", kept)
	}
}

func TestTrashPurgeAndEmpty(t *testing.T) {
	scope, st, token := libSetup(t)
	libWriteFile(t, filepath.Join(scope, "x.txt"), "x")
	libWriteFile(t, filepath.Join(scope, "dir", "y.txt"), "yy")

	for _, p := range []string{"/x.txt", "/dir"} {
		if rec := libDo(t, st, token, resourceDeleteHandler(diskcache.NewNoOp()), "", http.MethodDelete, p); rec.Code != http.StatusNoContent {
			t.Fatalf("delete %s: %d", p, rec.Code)
		}
	}
	items, _ := st.Library.TrashItems(1)
	if len(items) != 2 {
		t.Fatalf("want 2 trash items, got %d", len(items))
	}

	rec := libDoVars(t, st, token, trashDeleteHandler, http.MethodDelete, "/api/trash/x", map[string]string{"id": items[0].ID})
	if rec.Code != http.StatusNoContent {
		t.Fatalf("purge one: %d", rec.Code)
	}
	if _, err := os.Stat(filepath.Join(scope, library.TrashDirName, items[0].ID)); !os.IsNotExist(err) {
		t.Fatalf("purged item still on disk")
	}

	if rec := libDo(t, st, token, trashEmptyHandler, "", http.MethodDelete, "/api/trash"); rec.Code != http.StatusNoContent {
		t.Fatalf("empty trash: %d", rec.Code)
	}
	if left, _ := st.Library.TrashItems(1); len(left) != 0 {
		t.Fatalf("trash not empty: %d", len(left))
	}
}

func TestTrashExpiredItemsArePurged(t *testing.T) {
	scope, st, token := libSetup(t)
	libWriteFile(t, filepath.Join(scope, library.TrashDirName, "abc123"), "old")
	old := &library.TrashItem{ID: "abc123", UserID: 1, OriginalPath: "/old.txt", Name: "old.txt",
		DeletedAt: time.Now().Add(-library.TrashRetention - time.Hour).Unix()}
	if err := st.Library.SaveTrashItem(old); err != nil {
		t.Fatal(err)
	}
	rec := libDo(t, st, token, trashListHandler, "", http.MethodGet, "/api/trash")
	if rec.Body.String() != "[]" {
		t.Fatalf("expired item still listed: %s", rec.Body.String())
	}
	if _, err := os.Stat(filepath.Join(scope, library.TrashDirName, "abc123")); !os.IsNotExist(err) {
		t.Fatalf("expired item still on disk")
	}
}

func TestTrashDirIsNotReachableThroughResources(t *testing.T) {
	scope, st, token := libSetup(t)
	libWriteFile(t, filepath.Join(scope, "a.txt"), "a")
	libWriteFile(t, filepath.Join(scope, library.TrashDirName, "id1"), "secret")

	rec := libDo(t, st, token, resourceGetHandler, "", http.MethodGet, "/")
	if want := library.TrashDirName; contains(rec.Body.String(), want) {
		t.Fatalf("listing exposes the trash dir: %s", rec.Body.String())
	}
	for _, method := range []string{http.MethodGet, http.MethodDelete} {
		var fn handleFunc = resourceGetHandler
		if method == http.MethodDelete {
			fn = resourceDeleteHandler(diskcache.NewNoOp())
		}
		rec = libDo(t, st, token, fn, "", method, "/"+library.TrashDirName+"/id1")
		if rec.Code != http.StatusForbidden {
			t.Fatalf("%s on trash path: got %d, want 403", method, rec.Code)
		}
	}
}

func TestTrashItemsOfOtherUsersAreHidden(t *testing.T) {
	_, st, token := libSetup(t)
	other := &library.TrashItem{ID: "beef", UserID: 99, OriginalPath: "/x", DeletedAt: time.Now().Unix()}
	if err := st.Library.SaveTrashItem(other); err != nil {
		t.Fatal(err)
	}
	rec := libDoVars(t, st, token, trashRestoreHandler, http.MethodPost, "/api/trash/beef/restore", map[string]string{"id": "beef"})
	if rec.Code != http.StatusNotFound {
		t.Fatalf("restoring another user's item: got %d, want 404", rec.Code)
	}
}

func TestStarredLifecycle(t *testing.T) {
	scope, st, token := libSetup(t)
	libWriteFile(t, filepath.Join(scope, "docs", "a.txt"), "a")

	if rec := libDo(t, st, token, starredAddHandler, "/api/starred", http.MethodPost, "/api/starred/docs/a.txt"); rec.Code != http.StatusNoContent {
		t.Fatalf("star: %d %s", rec.Code, rec.Body.String())
	}
	if rec := libDo(t, st, token, starredAddHandler, "/api/starred", http.MethodPost, "/api/starred/missing.txt"); rec.Code != http.StatusNotFound {
		t.Fatalf("starring a missing file: got %d, want 404", rec.Code)
	}

	// Renaming the folder keeps the star.
	rec := libDo(t, st, token, resourcePatchHandler(diskcache.NewNoOp()), "", http.MethodPatch, "/docs?action=rename&destination=/arquivo")
	if rec.Code != http.StatusOK {
		t.Fatalf("rename: %d %s", rec.Code, rec.Body.String())
	}
	rec = libDo(t, st, token, starredListHandler, "", http.MethodGet, "/api/starred")
	var list []fileSummary
	if err := json.Unmarshal(rec.Body.Bytes(), &list); err != nil || len(list) != 1 || list[0].Path != "/arquivo/a.txt" {
		t.Fatalf("starred after rename: %s err=%v", rec.Body.String(), err)
	}

	// Deleting the item drops the star.
	if rec := libDo(t, st, token, resourceDeleteHandler(diskcache.NewNoOp()), "", http.MethodDelete, "/arquivo"); rec.Code != http.StatusNoContent {
		t.Fatalf("delete: %d", rec.Code)
	}
	if stars, _ := st.Library.Stars(1); len(stars) != 0 {
		t.Fatalf("star survived deletion: %+v", stars)
	}
}

func TestRecentListsNewestFilesFirst(t *testing.T) {
	scope, st, token := libSetup(t)
	old := filepath.Join(scope, "old.txt")
	libWriteFile(t, old, "o")
	_ = os.Chtimes(old, time.Now().Add(-48*time.Hour), time.Now().Add(-48*time.Hour))
	libWriteFile(t, filepath.Join(scope, "sub", "new.txt"), "n")
	libWriteFile(t, filepath.Join(scope, library.TrashDirName, "hidden"), "h")

	rec := libDo(t, st, token, recentHandler, "", http.MethodGet, "/api/recent?limit=10")
	var list []fileSummary
	if err := json.Unmarshal(rec.Body.Bytes(), &list); err != nil {
		t.Fatalf("decode: %v %s", err, rec.Body.String())
	}
	if len(list) != 2 || list[0].Path != "/sub/new.txt" || list[1].Path != "/old.txt" {
		t.Fatalf("unexpected recent list: %s", rec.Body.String())
	}
}

func contains(s, sub string) bool { return strings.Contains(s, sub) }

func TestTrashItemsCannotBeShared(t *testing.T) {
	scope := t.TempDir()
	key := []byte("library-test-key")
	perm := libPerm
	perm.Share = true
	st := scopedUserStorage(t, scope, perm, key)
	token := signToken(t, perm, key)
	libWriteFile(t, filepath.Join(scope, library.TrashDirName, "id1"), "secret")

	rec := libDo(t, st, token, sharePostHandler, "", http.MethodPost, "/"+library.TrashDirName+"/id1")
	if rec.Code != http.StatusForbidden {
		t.Fatalf("sharing a trash item: got %d, want 403", rec.Code)
	}
}

func TestQuickAccessListsRecentFolders(t *testing.T) {
	scope, st, token := libSetup(t)
	past := time.Now().Add(-72 * time.Hour)
	old := filepath.Join(scope, "antigo", "a.txt")
	libWriteFile(t, old, "aa")
	_ = os.Chtimes(old, past, past)
	libWriteFile(t, filepath.Join(scope, "projetos", "x.txt"), "xxx")
	libWriteFile(t, filepath.Join(scope, "projetos", "sub", "y.txt"), "yy")
	libWriteFile(t, filepath.Join(scope, "raiz.txt"), "r")
	libWriteFile(t, filepath.Join(scope, library.TrashDirName, "z"), "hidden")

	rec := libDo(t, st, token, quickAccessHandler, "", http.MethodGet, "/api/quick-access?limit=3")
	var list []folderSummary
	if err := json.Unmarshal(rec.Body.Bytes(), &list); err != nil {
		t.Fatalf("decode: %v %s", err, rec.Body.String())
	}
	if len(list) != 3 {
		t.Fatalf("want 3 folders, got %s", rec.Body.String())
	}
	if list[2].Path != "/antigo" || list[2].Files != 1 || list[2].Size != 2 {
		t.Fatalf("oldest folder should be last: %s", rec.Body.String())
	}
	if p := list[0].Path; p != "/projetos" && p != "/projetos/sub" {
		t.Fatalf("unexpected first folder %q", p)
	}
	for _, f := range list {
		if library.InTrash(f.Path) {
			t.Fatalf("trash exposed in quick access: %s", rec.Body.String())
		}
	}
}

func TestRestoreBringsBackStars(t *testing.T) {
	scope, st, token := libSetup(t)
	libWriteFile(t, filepath.Join(scope, "docs", "a.txt"), "a")
	libWriteFile(t, filepath.Join(scope, "docs", "sub", "b.txt"), "b")
	for _, p := range []string{"/docs", "/docs/sub/b.txt"} {
		if err := st.Library.AddStar(1, p); err != nil {
			t.Fatal(err)
		}
	}
	if rec := libDo(t, st, token, resourceDeleteHandler(diskcache.NewNoOp()), "", http.MethodDelete, "/docs"); rec.Code != http.StatusNoContent {
		t.Fatalf("delete: %d", rec.Code)
	}
	if stars, _ := st.Library.Stars(1); len(stars) != 0 {
		t.Fatalf("stars should be gone while trashed: %+v", stars)
	}
	// Something else now takes the original name: stars follow the new path.
	libWriteFile(t, filepath.Join(scope, "docs", "outro.txt"), "x")
	items, _ := st.Library.TrashItems(1)
	rec := libDoVars(t, st, token, trashRestoreHandler, http.MethodPost, "/api/trash/x/restore", map[string]string{"id": items[0].ID})
	if rec.Code != http.StatusOK {
		t.Fatalf("restore: %d %s", rec.Code, rec.Body.String())
	}
	stars, _ := st.Library.Stars(1)
	got := map[string]bool{}
	for _, s := range stars {
		got[s.Path] = true
	}
	if len(got) != 2 || !got["/docs (restaurado)"] || !got["/docs (restaurado)/sub/b.txt"] {
		t.Fatalf("restored stars = %v", got)
	}
}

func TestPurgeExpiredTrashForAllUsers(t *testing.T) {
	scope, st, _ := libSetup(t)
	libWriteFile(t, filepath.Join(scope, library.TrashDirName, "old1"), "old")
	libWriteFile(t, filepath.Join(scope, library.TrashDirName, "new1"), "new")
	now := time.Now()
	for _, it := range []*library.TrashItem{
		{ID: "old1", UserID: 1, OriginalPath: "/a", DeletedAt: now.Add(-library.TrashRetention - time.Minute).Unix()},
		{ID: "new1", UserID: 1, OriginalPath: "/b", DeletedAt: now.Add(-time.Hour).Unix()},
	} {
		if err := st.Library.SaveTrashItem(it); err != nil {
			t.Fatal(err)
		}
	}

	n, err := PurgeExpiredTrash(st, &settings.Server{Root: scope}, now)
	if err != nil || n != 1 {
		t.Fatalf("purged %d, err=%v; want 1", n, err)
	}
	if _, err := os.Stat(filepath.Join(scope, library.TrashDirName, "old1")); !os.IsNotExist(err) {
		t.Fatalf("expired item still on disk")
	}
	if _, err := os.Stat(filepath.Join(scope, library.TrashDirName, "new1")); err != nil {
		t.Fatalf("recent item was removed: %v", err)
	}
	if left, _ := st.Library.TrashItems(1); len(left) != 1 || left[0].ID != "new1" {
		t.Fatalf("records left: %+v", left)
	}
}

func TestRecentAndSearchFollowChangesMadeThroughNuvora(t *testing.T) {
	scope, st, token := libSetup(t)
	libWriteFile(t, filepath.Join(scope, "a.txt"), "a")

	count := func() int {
		rec := libDo(t, st, token, recentHandler, "", http.MethodGet, "/api/recent")
		var list []fileSummary
		if err := json.Unmarshal(rec.Body.Bytes(), &list); err != nil {
			t.Fatalf("decode: %v %s", err, rec.Body.String())
		}
		return len(list)
	}
	searchFor := func(q string) string {
		return libDo(t, st, token, searchHandler, "/api/search", http.MethodGet, "/api/search/?query="+q).Body.String()
	}
	if n := count(); n != 1 {
		t.Fatalf("want 1 file, got %d", n)
	}

	// A file written directly on disk only appears after the periodic rebuild.
	libWriteFile(t, filepath.Join(scope, "pasta", "b.txt"), "b")
	if n := count(); n != 1 {
		t.Fatalf("index not used: got %d files", n)
	}

	// A change reported by an API request is picked up on the next read.
	noop := withUser(func(http.ResponseWriter, *http.Request, *data) (int, error) { return http.StatusNoContent, nil })
	libDo(t, st, token, noop, "/api/resources", http.MethodPost, "/api/resources/pasta/")
	if n := count(); n != 2 {
		t.Fatalf("change not applied: got %d files", n)
	}
	if out := searchFor("b.txt"); !strings.Contains(out, `"path":"pasta/b.txt"`) {
		t.Fatalf("search did not find new file: %s", out)
	}

	// Deleting through the API removes it.
	if err := os.RemoveAll(filepath.Join(scope, "pasta")); err != nil {
		t.Fatal(err)
	}
	libDo(t, st, token, noop, "/api/resources", http.MethodDelete, "/api/resources/pasta")
	if out := searchFor("b"); strings.Contains(out, "b.txt") {
		t.Fatalf("deleted file still found: %s", out)
	}
	if out := searchFor("type:txt"); !strings.Contains(out, `"path":"a.txt"`) {
		t.Fatalf("type condition: %s", out)
	}
}
