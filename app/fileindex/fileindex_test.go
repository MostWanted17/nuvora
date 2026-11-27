package fileindex

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/spf13/afero"
)

func paths(s *Snapshot) []string {
	out := make([]string, len(s.Entries))
	for i, e := range s.Entries {
		out[i] = e.Path
	}
	return out
}

func equal(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func setup(t *testing.T) (string, *Manager, *Index, afero.Fs) {
	t.Helper()
	root := t.TempDir()
	os := afero.NewOsFs()
	for _, f := range []string{"a/x.txt", "a.txt", "a/b/y.txt", "c/z.txt"} {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(root, f)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := afero.WriteFile(os, filepath.Join(root, f), []byte("1"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	fs := afero.NewBasePathFs(os, root)
	m := NewManager()
	return root, m, m.For(root, fs), os
}

func TestBuildIsSortedAndComplete(t *testing.T) {
	_, _, ix, _ := setup(t)
	s, err := ix.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"/a", "/a.txt", "/a/b", "/a/b/y.txt", "/a/x.txt", "/c", "/c/z.txt"}
	if got := paths(s); !equal(got, want) {
		t.Fatalf("got %v", got)
	}
	if got := len(s.Under("/a")); got != 3 {
		t.Fatalf("Under(/a) = %d entries, want 3", got)
	}
}

func TestChangesAreAppliedIncrementally(t *testing.T) {
	root, m, ix, os := setup(t)
	if _, err := ix.Snapshot(); err != nil {
		t.Fatal(err)
	}

	// Rename a -> d, add a file, delete c.
	if err := os.Rename(filepath.Join(root, "a"), filepath.Join(root, "d")); err != nil {
		t.Fatal(err)
	}
	_ = afero.WriteFile(os, filepath.Join(root, "a!.txt"), []byte("1"), 0o644)
	_ = os.RemoveAll(filepath.Join(root, "c"))
	m.Changed(filepath.Join(root, "a"))
	m.Changed(filepath.Join(root, "d"))
	m.Changed(filepath.Join(root, "a!.txt"))
	m.Changed(filepath.Join(root, "c"))
	m.Changed(filepath.Join(root, "c", "z.txt")) // nested in another change
	m.Changed(filepath.Join(t.TempDir(), "x"))   // outside every index

	s, err := ix.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"/a!.txt", "/a.txt", "/d", "/d/b", "/d/b/y.txt", "/d/x.txt"}
	if got := paths(s); !equal(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestChangeAboveRootRebuilds(t *testing.T) {
	root, m, ix, os := setup(t)
	_, _ = ix.Snapshot()
	_ = os.RemoveAll(filepath.Join(root, "a"))
	m.Changed(filepath.Dir(root))
	s, _ := ix.Snapshot()
	if got := paths(s); !equal(got, []string{"/a.txt", "/c", "/c/z.txt"}) {
		t.Fatalf("got %v", got)
	}
}

func TestStaleIndexIsRebuiltInBackground(t *testing.T) {
	root, _, ix, os := setup(t)
	defer func(d time.Duration) { RefreshAfter = d }(RefreshAfter)
	RefreshAfter = 0

	_, _ = ix.Snapshot()
	_ = afero.WriteFile(os, filepath.Join(root, "novo.txt"), []byte("1"), 0o644)
	_, _ = ix.Snapshot() // starts the rebuild, still serves the old list

	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if s := ix.snap.Load(); len(s.Entries) == 8 {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("background rebuild did not pick up the new file")
}

func TestMaxEntries(t *testing.T) {
	_, _, ix, _ := setup(t)
	defer func(n int) { MaxEntries = n }(MaxEntries)
	MaxEntries = 3
	s, _ := ix.Snapshot()
	if len(s.Entries) != 3 || !s.Truncated {
		t.Fatalf("got %d entries, truncated=%v", len(s.Entries), s.Truncated)
	}
}

func TestSkippedSubtreesAreNotIndexed(t *testing.T) {
	root, _, _, os := setup(t)
	m := NewManager()
	ix := m.For(root, afero.NewBasePathFs(os, root), "/a")
	s, _ := ix.Snapshot()
	if got := paths(s); !equal(got, []string{"/a.txt", "/c", "/c/z.txt"}) {
		t.Fatalf("got %v", got)
	}
	// Changes inside a skipped subtree are ignored.
	m.Changed(filepath.Join(root, "a", "x.txt"))
	s, _ = ix.Snapshot()
	if len(s.Entries) != 3 {
		t.Fatalf("skipped change was indexed: %v", paths(s))
	}
}
