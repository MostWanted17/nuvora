package bolt

import (
	"path/filepath"
	"testing"

	"github.com/asdine/storm/v3"

	"nuvora/library"
)

func TestLibraryBackendRoundTrip(t *testing.T) {
	db, err := storm.Open(filepath.Join(t.TempDir(), "db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	l := libraryBackend{db: db}

	if err := l.SaveTrashItem(&library.TrashItem{ID: "a1", UserID: 1, OriginalPath: "/x", DeletedAt: 1}); err != nil {
		t.Fatal(err)
	}
	if err := l.SaveTrashItem(&library.TrashItem{ID: "b2", UserID: 2, OriginalPath: "/y", DeletedAt: 2}); err != nil {
		t.Fatal(err)
	}
	items, err := l.TrashItems(1)
	if err != nil || len(items) != 1 || items[0].ID != "a1" {
		t.Fatalf("TrashItems(1) = %+v, %v", items, err)
	}

	if err := l.AddStar(1, "/docs/a.txt"); err != nil {
		t.Fatal(err)
	}
	if err := l.AddStar(1, "/docs/a.txt"); err != nil {
		t.Fatal(err)
	}
	if err := l.MoveStarsWithPrefix(1, "/docs", "/arq"); err != nil {
		t.Fatal(err)
	}
	stars, err := l.Stars(1)
	if err != nil || len(stars) != 1 || stars[0].Path != "/arq/a.txt" {
		t.Fatalf("Stars(1) = %+v, %v", stars, err)
	}
	if err := l.RemoveStarsWithPrefix(1, "/arq"); err != nil {
		t.Fatal(err)
	}
	if stars, _ := l.Stars(1); len(stars) != 0 {
		t.Fatalf("stars left: %+v", stars)
	}
}
