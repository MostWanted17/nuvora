package fbhttp

import (
	"encoding/json"
	"net/http"
	"path/filepath"
	"testing"

	"nuvora/files"
)

func TestListingShowsFolderSizes(t *testing.T) {
	scope, st, token := libSetup(t)
	libWriteFile(t, filepath.Join(scope, "pasta", "a.txt"), "12345")
	libWriteFile(t, filepath.Join(scope, "pasta", "sub", "b.txt"), "123")
	libWriteFile(t, filepath.Join(scope, "vazia", ".keep"), "")
	libWriteFile(t, filepath.Join(scope, "c.txt"), "1")

	rec := libDo(t, st, token, resourceGetHandler, "", http.MethodGet, "/")
	var listing files.FileInfo
	if err := json.Unmarshal(rec.Body.Bytes(), &listing); err != nil {
		t.Fatalf("decode: %v %s", err, rec.Body.String())
	}
	got := map[string]int64{}
	for _, it := range listing.Items {
		got[it.Name] = it.Size
	}
	if got["pasta"] != 8 || got["vazia"] != 0 || got["c.txt"] != 1 {
		t.Fatalf("sizes = %v", got)
	}
}

func TestDirSizeEndpoint(t *testing.T) {
	scope, st, token := libSetup(t)
	libWriteFile(t, filepath.Join(scope, "pasta", "a.txt"), "12345")
	libWriteFile(t, filepath.Join(scope, "pasta", "sub", "b.txt"), "123")

	rec := libDo(t, st, token, dirSizeHandler, "/api/dirsize", http.MethodGet, "/api/dirsize/pasta")
	var res struct {
		Size     int64
		Complete bool
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil {
		t.Fatalf("decode: %v %s", err, rec.Body.String())
	}
	if res.Size != 8 || !res.Complete {
		t.Fatalf("got %+v", res)
	}
	if rec := libDo(t, st, token, dirSizeHandler, "/api/dirsize", http.MethodGet, "/api/dirsize/falta"); rec.Code != http.StatusNotFound {
		t.Fatalf("missing folder: %d", rec.Code)
	}
}
