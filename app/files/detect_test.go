package files

import (
	"os"
	"sync/atomic"
	"testing"

	"github.com/spf13/afero"
)

// countingFs counts how many times a file is opened.
type countingFs struct {
	afero.Fs
	opens atomic.Int32
}

func (c *countingFs) Open(name string) (afero.File, error) {
	c.opens.Add(1)
	return c.Fs.Open(name)
}

func (c *countingFs) OpenFile(name string, flag int, perm os.FileMode) (afero.File, error) {
	c.opens.Add(1)
	return c.Fs.OpenFile(name, flag, perm)
}

type allowEverything struct{}

func (allowEverything) Check(string) bool { return true }

func TestListingReadsHeaderOnlyWhenExtensionIsNotEnough(t *testing.T) {
	mem := afero.NewMemMapFs()
	write := func(name, content string) {
		if err := afero.WriteFile(mem, name, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("/d/notas.txt", "texto")
	write("/d/foto.jpg", "\xff\xd8\xff")
	write("/d/filme.mp4", "\x00\x00\x00")
	write("/d/doc.pdf", "%PDF")
	write("/d/LEIAME", "texto sem extensão")
	write("/d/dados.bin", "\x00\x01\x02\x00binario")

	fs := &countingFs{Fs: mem}
	dir, err := NewFileInfo(&FileOptions{
		Fs: fs, Path: "/d", Expand: true, ReadHeader: true, Checker: allowEverything{},
	})
	if err != nil {
		t.Fatal(err)
	}

	want := map[string]string{
		"notas.txt": "text", "foto.jpg": "image", "filme.mp4": "video",
		"doc.pdf": "pdf", "LEIAME": "text", "dados.bin": "blob",
	}
	for _, it := range dir.Items {
		if it.Type != want[it.Name] {
			t.Errorf("%s: type %q, want %q", it.Name, it.Type, want[it.Name])
		}
	}

	// One open for the directory itself, plus one per file whose type the
	// extension does not decide (LEIAME, dados.bin). Known extensions are
	// classified without opening the file.
	if got := fs.opens.Load(); got != 3 {
		t.Errorf("opened %d files, want 3 (directory + 2 without decisive extension)", got)
	}
}

func TestSubtitlesOnlyWhenOpeningTheVideo(t *testing.T) {
	mem := afero.NewMemMapFs()
	for _, f := range []string{"/v/filme.mp4", "/v/filme.pt.srt", "/v/outro.mkv"} {
		if err := afero.WriteFile(mem, f, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	dir, err := NewFileInfo(&FileOptions{Fs: mem, Path: "/v", Expand: true, Checker: allowEverything{}})
	if err != nil {
		t.Fatal(err)
	}
	for _, it := range dir.Items {
		if it.Subtitles != nil {
			t.Errorf("%s: listing must not look up subtitles, got %v", it.Name, it.Subtitles)
		}
	}

	file, err := NewFileInfo(&FileOptions{Fs: mem, Path: "/v/filme.mp4", Expand: true, Checker: allowEverything{}})
	if err != nil {
		t.Fatal(err)
	}
	if len(file.Subtitles) != 1 || file.Subtitles[0] != "/v/filme.pt.srt" {
		t.Fatalf("opening the video should find its subtitle, got %v", file.Subtitles)
	}
}
