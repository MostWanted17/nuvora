package fbhttp

import (
	"context"
	"errors"
	"net/http"
	"os"
	gopath "path"
	"path/filepath"
	"sync"
	"time"

	"github.com/spf13/afero"
)

// Folder sizes for the parts of the tree that are not indexed (the
// admin-only directory, usually the whole server). The listing sends -1 for
// them and the interface asks for each one here, after the list is shown.
const (
	dirSizeBudget = 20 * time.Second // longest walk for one folder
	dirSizeTTL    = 10 * time.Minute // how long a result is reused
)

type dirSizeResult struct {
	Size int64 `json:"size"`
	// Complete is false when the walk ran out of time: Size is then a
	// lower bound.
	Complete bool `json:"complete"`
	at       time.Time
}

var dirSizeCache = struct {
	sync.Mutex
	m map[string]dirSizeResult
}{m: map[string]dirSizeResult{}}

var errDirSizeBudget = errors.New("time budget exceeded")

func measureDir(ctx context.Context, d *data, root string) dirSizeResult {
	ctx, cancel := context.WithTimeout(ctx, dirSizeBudget)
	defer cancel()

	var total int64
	err := afero.Walk(d.user.Fs, root, func(p string, info os.FileInfo, err error) error {
		if ctx.Err() != nil {
			return errDirSizeBudget
		}
		if err != nil || info == nil {
			return nil // unreadable entries are skipped, not fatal
		}
		if info.IsDir() {
			if p != root && pseudoDirs[gopath.Base(p)] && isSkipRoot(d, gopath.Dir(p)) {
				return filepath.SkipDir
			}
			if !d.Check(p) {
				return filepath.SkipDir
			}
			return nil
		}
		if info.Mode().IsRegular() && d.Check(p) {
			total += info.Size()
		}
		return nil
	})
	return dirSizeResult{Size: total, Complete: err == nil, at: time.Now()}
}

var dirSizeHandler = withUser(func(w http.ResponseWriter, r *http.Request, d *data) (int, error) {
	p := slashClean(r.URL.Path)
	if !d.Check(p) {
		return http.StatusForbidden, nil
	}
	info, err := d.user.Fs.Stat(p)
	if err != nil {
		return errToStatus(err), err
	}
	if !info.IsDir() {
		return renderJSON(w, r, dirSizeResult{Size: info.Size(), Complete: true})
	}

	key := indexRoot(d) + "\x00" + p
	dirSizeCache.Lock()
	cached, ok := dirSizeCache.m[key]
	dirSizeCache.Unlock()
	if ok && time.Since(cached.at) < dirSizeTTL {
		return renderJSON(w, r, cached)
	}

	res := measureDir(r.Context(), d, p)
	if r.Context().Err() == nil {
		dirSizeCache.Lock()
		for k, v := range dirSizeCache.m {
			if time.Since(v.at) >= dirSizeTTL {
				delete(dirSizeCache.m, k)
			}
		}
		dirSizeCache.m[key] = res
		dirSizeCache.Unlock()
	}
	return renderJSON(w, r, res)
})
