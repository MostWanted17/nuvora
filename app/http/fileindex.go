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
	return fileIndex.For(indexRoot(d), d.user.Fs).Snapshot()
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
