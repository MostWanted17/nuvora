package fbhttp

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/asdine/storm/v3"

	"nuvora/settings"
	"nuvora/storage"
	"nuvora/storage/bolt"
)

func emptyStorage(t *testing.T) *storage.Storage {
	t.Helper()
	db, err := storm.Open(filepath.Join(t.TempDir(), "db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	st, err := bolt.NewStorage(db)
	if err != nil {
		t.Fatal(err)
	}
	if err := st.Settings.Save(&settings.Settings{Key: []byte("k"), MinimumPasswordLength: 12}); err != nil {
		t.Fatal(err)
	}
	return st
}

func setupDo(t *testing.T, st *storage.Storage, method, body string) *httptest.ResponseRecorder {
	t.Helper()
	var fn handleFunc = setupGetHandler
	if method == http.MethodPost {
		fn = setupPostHandler(time.Hour)
	}
	req := httptest.NewRequest(method, "/api/setup", strings.NewReader(body))
	rec := httptest.NewRecorder()
	handle(fn, "", st, &settings.Server{}).ServeHTTP(rec, req)
	return rec
}

func resetSetup() {
	setupState.Lock()
	setupState.code = ""
	setupState.Unlock()
}

func TestFirstRunSetupCreatesAdminOnce(t *testing.T) {
	t.Cleanup(resetSetup)
	st := emptyStorage(t)
	code, _ := NewSetupCode()
	if ok, err := EnableSetup(st, code); err != nil || !ok {
		t.Fatalf("setup should be required: ok=%v err=%v", ok, err)
	}
	if rec := setupDo(t, st, http.MethodGet, ""); !strings.Contains(rec.Body.String(), `"required":true`) {
		t.Fatalf("GET setup: %s", rec.Body.String())
	}

	if rec := setupDo(t, st, http.MethodPost, `{"code":"AAAA-AAAA-AAAA","username":"ana","password":"uma-palavra-longa"}`); rec.Code != http.StatusForbidden {
		t.Fatalf("wrong code: got %d, want 403", rec.Code)
	}
	if rec := setupDo(t, st, http.MethodPost, `{"code":"`+code+`","username":"ana","password":"curta"}`); rec.Code != http.StatusBadRequest {
		t.Fatalf("short password: got %d, want 400", rec.Code)
	}
	// The code is accepted without dashes and in lower case.
	lower := strings.ToLower(strings.ReplaceAll(code, "-", ""))
	rec := setupDo(t, st, http.MethodPost, `{"code":"`+lower+`","username":"ana","password":"uma-palavra-longa"}`)
	if rec.Code != http.StatusOK || strings.Count(rec.Body.String(), ".") != 2 {
		t.Fatalf("setup: %d %s", rec.Code, rec.Body.String())
	}
	u, err := st.Users.Get("", false, "ana")
	if err != nil || !u.Perm.Admin {
		t.Fatalf("admin not created: %+v err=%v", u, err)
	}

	// Single use: neither GET nor a second POST allow another setup.
	if rec := setupDo(t, st, http.MethodGet, ""); !strings.Contains(rec.Body.String(), `"required":false`) {
		t.Fatalf("setup still required: %s", rec.Body.String())
	}
	if rec := setupDo(t, st, http.MethodPost, `{"code":"`+code+`","username":"eve","password":"uma-palavra-longa"}`); rec.Code == http.StatusOK {
		t.Fatalf("second setup accepted")
	}
}

func TestSetupDisabledWhenUsersExist(t *testing.T) {
	t.Cleanup(resetSetup)
	st := scopedUserStorage(t, t.TempDir(), libPerm, []byte("k"))
	if ok, _ := EnableSetup(st, "ABCD-EFGH-JKMN"); ok {
		t.Fatal("setup enabled although a user exists")
	}
	if rec := setupDo(t, st, http.MethodPost, `{"code":"ABCD-EFGH-JKMN","username":"eve","password":"uma-palavra-longa"}`); rec.Code != http.StatusNotFound {
		t.Fatalf("got %d, want 404", rec.Code)
	}
}

func TestConcurrentSetupCreatesOneAdmin(t *testing.T) {
	t.Cleanup(resetSetup)
	st := emptyStorage(t)
	code, _ := NewSetupCode()
	_, _ = EnableSetup(st, code)
	var wg sync.WaitGroup
	for i := range 5 {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			name := string(rune('a' + i))
			setupDo(t, st, http.MethodPost, `{"code":"`+code+`","username":"`+name+`","password":"uma-palavra-longa"}`)
		}(i)
	}
	wg.Wait()
	list, _ := st.Users.Gets("", false)
	if len(list) != 1 {
		t.Fatalf("want exactly one admin, got %d", len(list))
	}
}
