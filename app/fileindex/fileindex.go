// Package fileindex keeps an in-memory list of every file and folder below a
// root directory, so that "Recentes", "Acesso rápido" and the search do not
// walk the disk on every request.
//
// How it stays current:
//   - built on first use (one walk of the tree);
//   - changes made through NUVORA are reported with Manager.Changed; only the
//     changed paths are walked again, on the next read;
//   - changes made directly on disk (or by commands) are picked up by a full
//     rebuild in the background, started by a read when the index is older than
//     RefreshAfter. Until then the old list keeps being served.
//
// Access rules are not applied here: callers filter the entries per user.
// Subtrees given as skip when the index is created are never indexed.
package fileindex

import (
	"os"
	gopath "path"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/spf13/afero"
)

var (
	// RefreshAfter is the age after which a read starts a background rebuild.
	RefreshAfter = 5 * time.Minute
	// MaxEntries caps the size of one index (about 100 bytes each). Trees
	// larger than this are indexed only partly, and Truncated reports it.
	MaxEntries = 1_000_000
)

// Entry is a file or folder. Path is slash-separated, relative to the index
// root and starts with "/".
type Entry struct {
	Path string
	Dir  bool
	Size int64
	Mod  time.Time
}

// Snapshot is an immutable, path-sorted view of the index.
type Snapshot struct {
	Entries   []Entry
	Built     time.Time
	Truncated bool
}

// Under returns the entries strictly below dir ("/" for all).
func (s *Snapshot) Under(dir string) []Entry {
	dir = clean(dir)
	if dir == "/" {
		return s.Entries
	}
	lo, hi := prefixRange(s.Entries, dir+"/")
	return s.Entries[lo:hi]
}

// Index is the index of one root directory.
type Index struct {
	root string
	fs   afero.Fs
	skip []string // slash paths relative to root, never indexed

	mu      sync.Mutex // guards pending and full
	pending []string
	full    bool

	work       sync.Mutex // serialises builds and incremental updates
	snap       atomic.Pointer[Snapshot]
	rebuilding atomic.Bool
	sinceBuild []string // paths applied while a background rebuild runs (guarded by work)
}

// Snapshot returns the current entries, applying pending changes first.
func (ix *Index) Snapshot() (*Snapshot, error) {
	ix.mu.Lock()
	clean := len(ix.pending) == 0 && !ix.full
	ix.mu.Unlock()
	s := ix.snap.Load()

	if !clean || s == nil {
		ix.work.Lock()
		ix.mu.Lock()
		pending, full := ix.pending, ix.full
		ix.pending, ix.full = nil, false
		ix.mu.Unlock()

		s = ix.snap.Load()
		switch {
		case s == nil || full:
			ns, err := build(ix.fs, ix.skip)
			if err != nil {
				ix.work.Unlock()
				return nil, err
			}
			s = ns
		case len(pending) > 0:
			s = apply(ix.fs, s, pending, ix.skip)
			if ix.rebuilding.Load() {
				ix.sinceBuild = append(ix.sinceBuild, pending...)
			}
		}
		ix.snap.Store(s)
		ix.work.Unlock()
	}

	if time.Since(s.Built) > RefreshAfter && ix.rebuilding.CompareAndSwap(false, true) {
		go ix.rebuild()
	}
	return s, nil
}

func (ix *Index) rebuild() {
	defer ix.rebuilding.Store(false)
	ns, err := build(ix.fs, ix.skip)
	if err != nil {
		return
	}
	ix.work.Lock()
	defer ix.work.Unlock()
	// Changes applied while the walk ran may be missing from it: redo them.
	if len(ix.sinceBuild) > 0 {
		ns = apply(ix.fs, ns, ix.sinceBuild, ix.skip)
		ix.sinceBuild = nil
	}
	ix.snap.Store(ns)
}

func (ix *Index) mark(rel string) {
	if skipped(rel, ix.skip) {
		return
	}
	ix.mu.Lock()
	defer ix.mu.Unlock()
	if rel == "/" {
		ix.full = true
		ix.pending = nil
		return
	}
	if !ix.full && len(ix.pending) < 10_000 {
		ix.pending = append(ix.pending, rel)
	} else {
		ix.full, ix.pending = true, nil
	}
}

// Manager holds one index per root directory.
type Manager struct {
	mu  sync.Mutex
	idx map[string]*Index
}

// NewManager returns an empty manager.
func NewManager() *Manager { return &Manager{idx: map[string]*Index{}} }

// For returns the index of root (an absolute directory), creating it if needed.
// fs must expose root as "/". skip lists subtrees (relative to root) that are
// never indexed; it is only used when the index is created.
func (m *Manager) For(root string, fs afero.Fs, skip ...string) *Index {
	root = filepath.Clean(root)
	m.mu.Lock()
	defer m.mu.Unlock()
	ix, ok := m.idx[root]
	if !ok {
		cleaned := make([]string, 0, len(skip))
		for _, s := range skip {
			cleaned = append(cleaned, clean(s))
		}
		ix = &Index{root: root, fs: fs, skip: cleaned}
		m.idx[root] = ix
	}
	return ix
}

// Changed reports that the file or folder at abs (an absolute path) was
// created, modified, moved or deleted.
func (m *Manager) Changed(abs string) {
	abs = filepath.Clean(abs)
	m.mu.Lock()
	defer m.mu.Unlock()
	for root, ix := range m.idx {
		if rel, ok := within(root, abs); ok {
			ix.mark(rel)
		} else if _, ok := within(abs, root); ok {
			ix.mark("/")
		}
	}
}

// within reports whether p is root or below it, and p relative to root.
func within(root, p string) (string, bool) {
	rel, err := filepath.Rel(root, p)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", false
	}
	return clean(filepath.ToSlash(rel)), true
}

func clean(p string) string { return gopath.Clean("/" + p) }

func skipped(p string, skip []string) bool {
	for _, s := range skip {
		if s == "/" || p == s || strings.HasPrefix(p, s+"/") {
			return true
		}
	}
	return false
}

func walk(fs afero.Fs, start string, out []Entry, limit int, skip []string) ([]Entry, bool) {
	truncated := false
	_ = afero.Walk(fs, start, func(p string, info os.FileInfo, err error) error {
		if err != nil || info == nil {
			return nil
		}
		p = clean(filepath.ToSlash(p))
		if p == "/" {
			return nil
		}
		if skipped(p, skip) {
			if info.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if len(out) >= limit {
			truncated = true
			return filepath.SkipAll
		}
		out = append(out, Entry{Path: p, Dir: info.IsDir(), Size: info.Size(), Mod: info.ModTime()})
		return nil
	})
	return out, truncated
}

func build(fs afero.Fs, skip []string) (*Snapshot, error) {
	if _, err := fs.Stat("/"); err != nil {
		return nil, err
	}
	entries, truncated := walk(fs, "/", nil, MaxEntries, skip)
	sort.Slice(entries, func(i, j int) bool { return entries[i].Path < entries[j].Path })
	return &Snapshot{Entries: entries, Built: time.Now(), Truncated: truncated}, nil
}

// apply walks the changed paths again and merges them into a copy of s.
func apply(fs afero.Fs, s *Snapshot, changed []string, skip []string) *Snapshot {
	// Normalise and drop paths nested in another changed path.
	paths := make([]string, 0, len(changed))
	for _, p := range changed {
		paths = append(paths, clean(p))
	}
	sort.Strings(paths)
	roots := paths[:0]
	for _, p := range paths {
		if n := len(roots); n > 0 && (roots[n-1] == p || strings.HasPrefix(p, roots[n-1]+"/")) {
			continue
		}
		roots = append(roots, p)
	}

	// Mark the entries replaced by each changed subtree.
	drop := make([][2]int, 0, 2*len(roots))
	for _, p := range roots {
		if i := sort.Search(len(s.Entries), func(i int) bool { return s.Entries[i].Path >= p }); i < len(s.Entries) && s.Entries[i].Path == p {
			drop = append(drop, [2]int{i, i + 1})
		}
		lo, hi := prefixRange(s.Entries, p+"/")
		drop = append(drop, [2]int{lo, hi})
	}
	sort.Slice(drop, func(i, j int) bool { return drop[i][0] < drop[j][0] })

	var added []Entry
	for _, p := range roots {
		added, _ = walk(fs, p, added, MaxEntries, skip)
	}
	sort.Slice(added, func(i, j int) bool { return added[i].Path < added[j].Path })

	out := make([]Entry, 0, len(s.Entries)+len(added))
	next, a := 0, 0
	emit := func(e Entry) {
		for a < len(added) && added[a].Path < e.Path {
			out = append(out, added[a])
			a++
		}
		out = append(out, e)
	}
	for _, r := range drop {
		for ; next < r[0]; next++ {
			emit(s.Entries[next])
		}
		next = max(next, r[1])
	}
	for ; next < len(s.Entries); next++ {
		emit(s.Entries[next])
	}
	out = append(out, added[a:]...)

	truncated := s.Truncated
	if len(out) > MaxEntries {
		out, truncated = out[:MaxEntries], true
	}
	return &Snapshot{Entries: out, Built: s.Built, Truncated: truncated}
}

// prefixRange returns the range of entries whose path starts with prefix
// (entries sharing a prefix are contiguous in sorted order).
func prefixRange(e []Entry, prefix string) (int, int) {
	lo := sort.Search(len(e), func(i int) bool { return e[i].Path >= prefix })
	hi := lo + sort.Search(len(e)-lo, func(i int) bool { return !strings.HasPrefix(e[lo+i].Path, prefix) })
	return lo, hi
}
