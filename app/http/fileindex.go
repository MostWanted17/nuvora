package fbhttp

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"nuvora/fileindex"
	"nuvora/files"
	"nuvora/library"
)

// fileIndex serves "Recentes", "Acesso rápido" and the search from memory
// instead of walking the user's tree on every request (see docs/desempenho.md).
var fileIndex = fileindex.NewManager()

// indexRoot returns the absolute directory the user's file system exposes as "/".
func indexRoot(d *data) string {
	if bp := files.BasePath(d.user.Fs); bp != nil {
		if root, err := bp.RealPath("/"); err == nil {
			return root
		}
	}
	return fmt.Sprintf("fs:%p", d.user.Fs)
}

// userIndex returns the index snapshot of the user's tree. Entries are not
// filtered: callers must apply d.Check.
func userIndex(d *data) (*fileindex.Snapshot, error) {
	return fileIndex.For(indexRoot(d), d.user.Fs, indexSkip(d)...).Snapshot()
}

// indexSkip returns the part of the user's tree that is not indexed: the
// admin-only directory (usually the whole server mounted at /servidor), which
// would be far too large and is searched on disk instead.
func indexSkip(d *data) []string {
	if d.server == nil || d.server.AdminOnlyDir == "" {
		return nil
	}
	dir := slashClean(d.server.AdminOnlyDir)
	scope := slashClean(d.user.Scope)
	switch {
	case library.HasPathPrefix(scope, dir):
		return []string{"/"}
	case library.HasPathPrefix(dir, scope):
		return []string{slashClean(strings.TrimPrefix(dir, strings.TrimRight(scope, "/")))}
	}
	return nil
}

// notIndexed reports whether p (a path in the user's tree) is outside the index.
func notIndexed(d *data, p string) bool {
	p = slashClean(p)
	for _, s := range indexSkip(d) {
		if library.HasPathPrefix(p, s) {
			return true
		}
	}
	return false
}

// reportFileChanges tells the index which paths a request may have changed.
func reportFileChanges(r *http.Request, prefix string, d *data) {
	if d.user == nil {
		return
	}
	readOnly := r.Method == http.MethodGet || r.Method == http.MethodHead || r.Method == http.MethodOptions
	switch {
	case prefix == "/api/command":
		// Commands can change anything in the scope.
		fileIndex.Changed(indexRoot(d))
	case readOnly:
		return
	case prefix == "/api/resources" || prefix == "/api/tus":
		fileIndex.Changed(d.user.FullPath(r.URL.Path))
		if dst := r.URL.Query().Get("destination"); dst != "" {
			if dst, err := url.QueryUnescape(dst); err == nil {
				fileIndex.Changed(d.user.FullPath(dst))
			}
		}
	case strings.HasPrefix(r.URL.Path, "/api/trash"):
		if strings.HasSuffix(r.URL.Path, "/restore") {
			fileIndex.Changed(indexRoot(d))
		} else {
			fileIndex.Changed(d.user.FullPath("/" + library.TrashDirName))
		}
	}
}

// fillFolderSizes sets the size of each folder in a listing to the total size
// of the files inside it, taken from the index. Folders outside the index (the
// admin-only directory) or an index that was cut short get -1, which the
// interface shows as unknown, instead of the meaningless size of the directory
// entry itself.
func fillFolderSizes(d *data, listing *files.Listing) {
	if listing == nil {
		return
	}
	hasDirs := false
	for _, it := range listing.Items {
		if it.IsDir {
			hasDirs = true
			break
		}
	}
	if !hasDirs {
		return
	}
	snap, err := userIndex(d)
	if err != nil || snap.Truncated {
		snap = nil
	}
	checkRules := len(d.settings.Rules) > 0 || len(d.user.Rules) > 0
	for _, it := range listing.Items {
		if !it.IsDir {
			continue
		}
		if snap == nil || notIndexed(d, it.Path) {
			it.Size = -1
			continue
		}
		var total int64
		for _, e := range snap.Under(it.Path) {
			if e.Dir || (checkRules && !d.Check(e.Path)) {
				continue
			}
			total += e.Size
		}
		it.Size = total
	}
}
