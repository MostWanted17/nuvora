package fbhttp

import (
	"net/http"
	"sync"
	"sync/atomic"
	"time"
)

// scanCache keeps, per user, the result of walking the user's tree, so that
// "Recentes" and "Acesso rápido" do not walk the whole disk on every request.
//
// An entry is valid for scanCacheTTL and only while no change was made through
// NUVORA since it was built: every mutating API request bumps scanGeneration,
// which invalidates all entries (a write by one user can be visible to others
// who share the same scope). Changes made directly on disk show up after the TTL.
const (
	scanCacheTTL        = 60 * time.Second
	scanCacheMaxEntries = 64
)

var scanGeneration atomic.Uint64

type scanEntry struct {
	gen   uint64
	built time.Time
	files []fileCandidate
}

var scanCache = struct {
	sync.Mutex
	m map[scanKey]scanEntry
}{m: map[scanKey]scanEntry{}}

// scanKey includes the scope so a changed scope never serves old results.
type scanKey struct {
	id    uint
	scope string
}

// invalidateScanCacheOnWrite bumps the generation after any request that may
// change files, users or rules.
func invalidateScanCacheOnWrite(r *http.Request) {
	switch r.Method {
	case http.MethodGet, http.MethodHead, http.MethodOptions:
		return
	}
	scanGeneration.Add(1)
}

// cachedUserFiles returns the user's files from the cache, walking the tree
// only when the entry is missing, stale or invalidated. The returned slice is
// shared: callers must not modify it.
func cachedUserFiles(d *data) ([]fileCandidate, error) {
	gen := scanGeneration.Load()
	now := time.Now()

	scanCache.Lock()
	e, ok := scanCache.m[scanKey{d.user.ID, d.user.Scope}]
	scanCache.Unlock()
	if ok && e.gen == gen && now.Sub(e.built) < scanCacheTTL {
		return e.files, nil
	}

	found, err := walkUserFiles(d)
	if err != nil {
		return nil, err
	}

	scanCache.Lock()
	if len(scanCache.m) >= scanCacheMaxEntries {
		clear(scanCache.m)
	}
	scanCache.m[scanKey{d.user.ID, d.user.Scope}] = scanEntry{gen: gen, built: now, files: found}
	scanCache.Unlock()
	return found, nil
}
