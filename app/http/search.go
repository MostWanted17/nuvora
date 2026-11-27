package fbhttp

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	gopath "path"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/spf13/afero"

	"nuvora/search"
)

const searchPingInterval = 5

var searchHandler = withUser(func(w http.ResponseWriter, r *http.Request, d *data) (int, error) {
	response := make(chan map[string]interface{})
	ctx, cancel := context.WithCancelCause(r.Context())
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		// Avoid connection timeout
		timeout := time.NewTimer(searchPingInterval * time.Second)
		defer timeout.Stop()
		for {
			var err error
			var infoBytes []byte
			select {
			case info := <-response:
				if info == nil {
					return
				}
				infoBytes, err = json.Marshal(info)
			case <-timeout.C:
				// Send a heartbeat packet
				infoBytes = nil
			case <-ctx.Done():
				return
			}
			if err != nil {
				cancel(err)
				return
			}
			_, err = w.Write(infoBytes)
			if err == nil {
				_, err = w.Write([]byte("\n"))
			}
			if err != nil {
				cancel(err)
				return
			}
			if flusher, ok := w.(http.Flusher); ok {
				flusher.Flush()
			}
		}
	}()
	match := search.Matcher(r.URL.Query().Get("query"))
	scope := slashClean(r.URL.Path)

	if notIndexed(d, scope) {
		err := searchOnDisk(ctx, d, scope, match, response)
		close(response)
		wg.Wait()
		if err == nil {
			err = context.Cause(ctx)
		}
		if err != nil && !errors.Is(err, context.Canceled) {
			return http.StatusInternalServerError, err
		}
		return 0, nil
	}

	snap, err := userIndex(d)
	if err == nil {
	results:
		for _, e := range snap.Under(scope) {
			if !d.Check(e.Path) || !match(e.Path) {
				continue
			}
			rel := strings.TrimPrefix(strings.TrimPrefix(e.Path, scope), "/")
			select {
			case <-ctx.Done():
				break results
			case response <- map[string]interface{}{"dir": e.Dir, "path": rel}:
			}
		}
	}
	close(response)
	wg.Wait()
	if err == nil {
		err = context.Cause(ctx)
	}
	// ignore cancellation errors from user aborts
	if err != nil && !errors.Is(err, context.Canceled) {
		return http.StatusInternalServerError, err
	}

	return 0, nil
})

// pseudoDirs are skipped when searching the server's own file system: they
// hold kernel and device files, not user data, and some never end.
var pseudoDirs = map[string]bool{"proc": true, "sys": true, "dev": true, "run": true}

// searchOnDisk walks the disk below scope, for the parts of the tree that are
// not indexed (the admin-only directory).
func searchOnDisk(ctx context.Context, d *data, scope string, match func(string) bool, response chan<- map[string]interface{}) error {
	return afero.Walk(d.user.Fs, scope, func(p string, info os.FileInfo, err error) error {
		if ctx.Err() != nil {
			return context.Cause(ctx)
		}
		if err != nil || info == nil {
			return nil
		}
		p = slashClean(p)
		if p == scope {
			return nil
		}
		if info.IsDir() && pseudoDirs[gopath.Base(p)] && notIndexed(d, gopath.Dir(p)) && isSkipRoot(d, gopath.Dir(p)) {
			return filepath.SkipDir
		}
		if !d.Check(p) {
			if info.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if !match(p) {
			return nil
		}
		rel := strings.TrimPrefix(strings.TrimPrefix(p, scope), "/")
		select {
		case <-ctx.Done():
			return context.Cause(ctx)
		case response <- map[string]interface{}{"dir": info.IsDir(), "path": rel}:
		}
		return nil
	})
}

// isSkipRoot reports whether p is exactly the root of a non-indexed subtree
// (the mounted server root, whose proc/sys/dev/run are skipped).
func isSkipRoot(d *data, p string) bool {
	for _, s := range indexSkip(d) {
		if slashClean(p) == s {
			return true
		}
	}
	return false
}
