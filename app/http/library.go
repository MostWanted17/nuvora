package fbhttp

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	gopath "path"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/gorilla/mux"
	"github.com/spf13/afero"

	fberrors "nuvora/errors"
	"nuvora/files"
	"nuvora/library"
	"nuvora/settings"
	"nuvora/storage"
)

// ---------------------------------------------------------------- Lixo (trash)

func newTrashID() (string, error) {
	b := make([]byte, 12)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// moveToTrash moves file into the user's trash directory and records it.
func moveToTrash(d *data, file *files.FileInfo) error {
	id, err := newTrashID()
	if err != nil {
		return err
	}
	item := &library.TrashItem{
		ID:           id,
		UserID:       d.user.ID,
		OriginalPath: file.Path,
		Name:         file.Name,
		IsDir:        file.IsDir,
		Size:         file.Size,
		DeletedAt:    time.Now().Unix(),
	}
	if file.IsDir {
		item.Size = dirSize(d.user.Fs, file.Path)
	}
	if stars, err := d.store.Library.Stars(d.user.ID); err == nil {
		for _, s := range stars {
			if library.HasPathPrefix(s.Path, file.Path) {
				item.Stars = append(item.Stars, strings.TrimPrefix(s.Path, strings.TrimRight(file.Path, "/")))
			}
		}
	}

	if err := d.user.Fs.MkdirAll(library.TrashDir, 0o700); err != nil {
		return err
	}
	if err := d.user.Fs.Rename(file.Path, item.StoredPath()); err != nil {
		return err
	}
	if err := d.store.Library.SaveTrashItem(item); err != nil {
		// Keep the filesystem and the records consistent: put it back.
		if rerr := d.user.Fs.Rename(item.StoredPath(), file.Path); rerr != nil {
			log.Printf("ERROR: trash record failed and could not restore %s: %v", file.Path, rerr)
		}
		return err
	}
	return nil
}

func dirSize(fs afero.Fs, root string) int64 {
	var total int64
	_ = afero.Walk(fs, root, func(_ string, info os.FileInfo, err error) error {
		if err == nil && info != nil && !info.IsDir() {
			total += info.Size()
		}
		return nil
	})
	return total
}

// purgeTrashItem permanently removes a trashed item and its record.
func purgeTrashItem(d *data, item *library.TrashItem) error {
	return purgeFromFs(d.user.Fs, d.store.Library, item)
}

func purgeFromFs(fs afero.Fs, store library.Store, item *library.TrashItem) error {
	if err := fs.RemoveAll(item.StoredPath()); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return store.DeleteTrashItem(item.ID)
}

// TrashJanitorInterval is how often the server purges expired trash items.
const TrashJanitorInterval = time.Hour

// PurgeExpiredTrash permanently removes, for every user, the trash items that
// are past library.TrashRetention. It returns how many items were purged.
func PurgeExpiredTrash(st *storage.Storage, server *settings.Server, now time.Time) (int, error) {
	list, err := st.Users.Gets(server.Root, server.FollowExternalSymlinks)
	if err != nil {
		return 0, err
	}
	purged := 0
	for _, u := range list {
		items, err := st.Library.TrashItems(u.ID)
		if err != nil {
			return purged, err
		}
		for _, it := range items {
			if !it.Expired(now) {
				continue
			}
			if err := purgeFromFs(u.Fs, st.Library, it); err != nil {
				log.Printf("WARNING: could not purge expired trash item %s of %s: %v", it.ID, u.Username, err)
				continue
			}
			purged++
		}
	}
	return purged, nil
}

// RunTrashJanitor purges expired trash items now and then every interval,
// until ctx is cancelled. Users who never open the trash are covered too.
func RunTrashJanitor(ctx context.Context, st *storage.Storage, server *settings.Server, interval time.Duration) {
	run := func() {
		n, err := PurgeExpiredTrash(st, server, time.Now())
		if err != nil {
			log.Printf("WARNING: trash purge failed: %v", err)
			return
		}
		if n > 0 {
			log.Printf("Trash: purged %d expired item(s)", n)
		}
		if st.Sessions != nil {
			if _, err := st.Sessions.PurgeExpired(time.Now().Unix()); err != nil {
				log.Printf("WARNING: could not purge expired token revocations: %v", err)
			}
		}
	}
	run()
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			run()
		}
	}
}

// userTrash lists the user's trash, purging expired items on the way.
func userTrash(d *data) ([]*library.TrashItem, error) {
	items, err := d.store.Library.TrashItems(d.user.ID)
	if err != nil {
		return nil, err
	}
	now := time.Now()
	kept := items[:0]
	for _, it := range items {
		if it.Expired(now) {
			if err := purgeTrashItem(d, it); err != nil {
				log.Printf("WARNING: could not purge expired trash item %s: %v", it.ID, err)
				kept = append(kept, it)
			}
			continue
		}
		kept = append(kept, it)
	}
	return kept, nil
}

// ownTrashItem loads a trash item and checks that it belongs to the user.
func ownTrashItem(d *data, id string) (*library.TrashItem, int, error) {
	item, err := d.store.Library.GetTrashItem(id)
	if errors.Is(err, fberrors.ErrNotExist) {
		return nil, http.StatusNotFound, nil
	}
	if err != nil {
		return nil, http.StatusInternalServerError, err
	}
	if item.UserID != d.user.ID {
		return nil, http.StatusNotFound, nil
	}
	return item, 0, nil
}

var trashListHandler = withUser(func(w http.ResponseWriter, r *http.Request, d *data) (int, error) {
	items, err := userTrash(d)
	if err != nil {
		return http.StatusInternalServerError, err
	}
	return renderJSON(w, r, items)
})

// restoreTarget picks a free path for a restored item, adding
// " (restaurado)", " (restaurado 2)", ... when the original path is taken.
func restoreTarget(fs afero.Fs, original string) string {
	if _, err := fs.Stat(original); errors.Is(err, os.ErrNotExist) {
		return original
	}
	dir, base := gopath.Split(original)
	ext := gopath.Ext(base)
	name := strings.TrimSuffix(base, ext)
	for i := 1; ; i++ {
		suffix := " (restaurado)"
		if i > 1 {
			suffix = fmt.Sprintf(" (restaurado %d)", i)
		}
		candidate := gopath.Join(dir, name+suffix+ext)
		if _, err := fs.Stat(candidate); errors.Is(err, os.ErrNotExist) {
			return candidate
		}
	}
}

var trashRestoreHandler = withUser(func(w http.ResponseWriter, r *http.Request, d *data) (int, error) {
	if !d.user.Perm.Create {
		return http.StatusForbidden, nil
	}
	item, status, err := ownTrashItem(d, mux.Vars(r)["id"])
	if item == nil {
		return status, err
	}

	target := restoreTarget(d.user.Fs, item.OriginalPath)
	if !d.Check(target) {
		return http.StatusForbidden, nil
	}
	if err := d.user.Fs.MkdirAll(gopath.Dir(target), d.settings.DirMode); err != nil {
		return errToStatus(err), err
	}
	if err := d.user.Fs.Rename(item.StoredPath(), target); err != nil {
		return errToStatus(err), err
	}
	if err := d.store.Library.DeleteTrashItem(item.ID); err != nil {
		return http.StatusInternalServerError, err
	}
	// Bring back the stars the item (and its contents) had when deleted.
	for _, rel := range item.Stars {
		if err := d.store.Library.AddStar(d.user.ID, target+rel); err != nil {
			log.Printf("WARNING: could not restore star %s: %v", target+rel, err)
		}
	}
	return renderJSON(w, r, map[string]string{"path": target})
})

var trashDeleteHandler = withUser(func(_ http.ResponseWriter, r *http.Request, d *data) (int, error) {
	if !d.user.Perm.Delete {
		return http.StatusForbidden, nil
	}
	item, status, err := ownTrashItem(d, mux.Vars(r)["id"])
	if item == nil {
		return status, err
	}
	if err := purgeTrashItem(d, item); err != nil {
		return errToStatus(err), err
	}
	return http.StatusNoContent, nil
})

var trashEmptyHandler = withUser(func(_ http.ResponseWriter, _ *http.Request, d *data) (int, error) {
	if !d.user.Perm.Delete {
		return http.StatusForbidden, nil
	}
	items, err := d.store.Library.TrashItems(d.user.ID)
	if err != nil {
		return http.StatusInternalServerError, err
	}
	for _, it := range items {
		if err := purgeTrashItem(d, it); err != nil {
			return errToStatus(err), err
		}
	}
	return http.StatusNoContent, nil
})

// ------------------------------------------------- Com estrela e Recentes

// fileSummary is the listing entry returned by the starred and recent views.
type fileSummary struct {
	Path     string    `json:"path"`
	Name     string    `json:"name"`
	Size     int64     `json:"size"`
	Modified time.Time `json:"modified"`
	IsDir    bool      `json:"isDir"`
	Type     string    `json:"type"`
	Starred  bool      `json:"starred"`
}

func summarize(d *data, p string) (*fileSummary, error) {
	file, err := files.NewFileInfo(&files.FileOptions{
		Fs:         d.user.Fs,
		Path:       p,
		Modify:     d.user.Perm.Modify,
		Expand:     false,
		ReadHeader: false,
		Checker:    d,
	})
	if err != nil {
		return nil, err
	}
	return &fileSummary{
		Path:     file.Path,
		Name:     file.Name,
		Size:     file.Size,
		Modified: file.ModTime,
		IsDir:    file.IsDir,
		Type:     file.Type,
	}, nil
}

func starredSet(d *data) map[string]bool {
	set := map[string]bool{}
	stars, err := d.store.Library.Stars(d.user.ID)
	if err != nil {
		return set
	}
	for _, s := range stars {
		set[s.Path] = true
	}
	return set
}

var starredListHandler = withUser(func(w http.ResponseWriter, r *http.Request, d *data) (int, error) {
	stars, err := d.store.Library.Stars(d.user.ID)
	if err != nil {
		return http.StatusInternalServerError, err
	}
	out := []*fileSummary{}
	for _, s := range stars {
		sum, err := summarize(d, s.Path)
		if err != nil {
			// The item was removed or is no longer reachable: drop the star.
			if errors.Is(err, os.ErrNotExist) || errors.Is(err, fberrors.ErrNotExist) {
				_ = d.store.Library.RemoveStar(d.user.ID, s.Path)
			}
			continue
		}
		sum.Starred = true
		out = append(out, sum)
	}
	return renderJSON(w, r, out)
})

func cleanStarPath(p string) string {
	p = gopath.Clean("/" + p)
	return p
}

var starredAddHandler = withUser(func(_ http.ResponseWriter, r *http.Request, d *data) (int, error) {
	p := cleanStarPath(r.URL.Path)
	if p == "/" {
		return http.StatusBadRequest, nil
	}
	if _, err := summarize(d, p); err != nil {
		return errToStatus(err), err
	}
	if err := d.store.Library.AddStar(d.user.ID, p); err != nil {
		return http.StatusInternalServerError, err
	}
	return http.StatusNoContent, nil
})

var starredDeleteHandler = withUser(func(_ http.ResponseWriter, r *http.Request, d *data) (int, error) {
	if err := d.store.Library.RemoveStar(d.user.ID, cleanStarPath(r.URL.Path)); err != nil {
		return http.StatusInternalServerError, err
	}
	return http.StatusNoContent, nil
})

const (
	recentDefaultLimit = 50
	recentMaxLimit     = 200
	// recentScanBudget caps how many entries one request may visit so a very
	// large tree cannot turn this endpoint into an expensive full scan.
	recentScanBudget = 20000
)

var errScanBudget = errors.New("scan budget reached")

// fileCandidate is a regular file found while walking the user's tree.
type fileCandidate struct {
	path string
	mod  time.Time
	size int64
}

// walkUserFiles lists the files the user may see (rules and trash applied),
// visiting at most recentScanBudget entries.
func walkUserFiles(d *data) ([]fileCandidate, error) {
	var found []fileCandidate
	visited := 0
	err := afero.Walk(d.user.Fs, "/", func(fPath string, info os.FileInfo, err error) error {
		visited++
		if visited > recentScanBudget {
			return errScanBudget
		}
		if err != nil || info == nil {
			return nil
		}
		fPath = slashClean(fPath)
		if !d.Check(fPath) {
			if info.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if !info.IsDir() {
			found = append(found, fileCandidate{path: fPath, mod: info.ModTime(), size: info.Size()})
		}
		return nil
	})
	if err != nil && !errors.Is(err, errScanBudget) {
		return nil, err
	}
	return found, nil
}

var recentHandler = withUser(func(w http.ResponseWriter, r *http.Request, d *data) (int, error) {
	limit := recentDefaultLimit
	if v, err := strconv.Atoi(r.URL.Query().Get("limit")); err == nil && v > 0 {
		limit = min(v, recentMaxLimit)
	}

	cached, err := cachedUserFiles(d)
	if err != nil {
		return http.StatusInternalServerError, err
	}
	found := slices.Clone(cached)

	sort.Slice(found, func(i, j int) bool { return found[i].mod.After(found[j].mod) })
	if len(found) > limit {
		found = found[:limit]
	}

	starred := starredSet(d)
	out := []*fileSummary{}
	for _, c := range found {
		sum, err := summarize(d, c.path)
		if err != nil {
			continue
		}
		sum.Starred = starred[sum.Path]
		out = append(out, sum)
	}
	return renderJSON(w, r, out)
})

// folderSummary is a card in "Acesso rápido".
type folderSummary struct {
	Path     string    `json:"path"`
	Name     string    `json:"name"`
	Files    int       `json:"files"`
	Size     int64     `json:"size"`
	Modified time.Time `json:"modified"`
}

const quickAccessDefault = 4

// quickAccessHandler returns the folders holding the most recently modified
// files, with the number of files and total size below each one.
var quickAccessHandler = withUser(func(w http.ResponseWriter, r *http.Request, d *data) (int, error) {
	limit := quickAccessDefault
	if v, err := strconv.Atoi(r.URL.Query().Get("limit")); err == nil && v > 0 {
		limit = min(v, 12)
	}
	found, err := cachedUserFiles(d)
	if err != nil {
		return http.StatusInternalServerError, err
	}

	latest := map[string]time.Time{}
	for _, f := range found {
		dir := gopath.Dir(f.path)
		if dir == "/" {
			continue
		}
		if f.mod.After(latest[dir]) {
			latest[dir] = f.mod
		}
	}
	dirs := make([]string, 0, len(latest))
	for dir := range latest {
		dirs = append(dirs, dir)
	}
	sort.Slice(dirs, func(i, j int) bool {
		if latest[dirs[i]].Equal(latest[dirs[j]]) {
			return dirs[i] < dirs[j]
		}
		return latest[dirs[i]].After(latest[dirs[j]])
	})
	if len(dirs) > limit {
		dirs = dirs[:limit]
	}

	out := []*folderSummary{}
	for _, dir := range dirs {
		sum := &folderSummary{Path: dir, Name: gopath.Base(dir), Modified: latest[dir]}
		for _, f := range found {
			if library.HasPathPrefix(f.path, dir) {
				sum.Files++
				sum.Size += f.size
			}
		}
		out = append(out, sum)
	}
	return renderJSON(w, r, out)
})
