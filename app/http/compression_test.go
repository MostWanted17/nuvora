package fbhttp

import (
	"compress/gzip"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"nuvora/settings"
)

func TestRenderJSONCompressesLargeBodiesWhenAccepted(t *testing.T) {
	big := map[string]string{"x": strings.Repeat("ficheiro ", 500)}

	// Without Accept-Encoding: plain JSON.
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	if _, err := renderJSON(rec, req, big); err != nil {
		t.Fatal(err)
	}
	if rec.Header().Get("Content-Encoding") != "" || !strings.HasPrefix(rec.Body.String(), `{"x":`) {
		t.Fatalf("plain response expected, got encoding %q", rec.Header().Get("Content-Encoding"))
	}

	// With gzip accepted: compressed, and decompresses to the same JSON.
	req.Header.Set("Accept-Encoding", "gzip, br")
	rec = httptest.NewRecorder()
	if _, err := renderJSON(rec, req, big); err != nil {
		t.Fatal(err)
	}
	if rec.Header().Get("Content-Encoding") != "gzip" {
		t.Fatal("expected gzip response")
	}
	zr, err := gzip.NewReader(rec.Body)
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(zr)
	if !strings.HasPrefix(string(body), `{"x":"ficheiro `) {
		t.Fatalf("bad decompressed body: %.40s", body)
	}

	// Small bodies are not worth compressing.
	rec = httptest.NewRecorder()
	if _, err := renderJSON(rec, req, map[string]bool{"ok": true}); err != nil {
		t.Fatal(err)
	}
	if rec.Header().Get("Content-Encoding") != "" {
		t.Fatal("small body should not be compressed")
	}
}

func TestStaticAssetsGzipAndCaching(t *testing.T) {
	var gz strings.Builder
	zw := gzip.NewWriter(&gz)
	_, _ = zw.Write([]byte("body{color:red}"))
	_ = zw.Close()

	assets := fstest.MapFS{
		"public/index.html":          {Data: []byte("<html></html>")},
		"assets/index-abc123.css":    {Data: []byte("body{color:red}")},
		"assets/index-abc123.css.gz": {Data: []byte(gz.String())},
		"assets/small-def456.js":     {Data: []byte("1")},
		"img/logo.svg":               {Data: []byte("<svg/>")},
	}
	st := emptyStorage(t)
	_, static := getStaticHandlers(st, &settings.Server{}, assets)

	get := func(p, enc string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodGet, "/static/"+p, nil)
		if enc != "" {
			req.Header.Set("Accept-Encoding", enc)
		}
		rec := httptest.NewRecorder()
		static.ServeHTTP(rec, req)
		return rec
	}

	rec := get("assets/index-abc123.css", "gzip")
	if rec.Code != http.StatusOK || rec.Header().Get("Content-Encoding") != "gzip" ||
		!strings.HasPrefix(rec.Header().Get("Content-Type"), "text/css") {
		t.Fatalf("css gz: %d enc=%q type=%q", rec.Code, rec.Header().Get("Content-Encoding"), rec.Header().Get("Content-Type"))
	}
	if cc := rec.Header().Get("Cache-Control"); !strings.Contains(cc, "immutable") {
		t.Fatalf("hashed asset cache: %q", cc)
	}

	rec = get("assets/index-abc123.css", "")
	if rec.Header().Get("Content-Encoding") != "" || rec.Body.String() != "body{color:red}" {
		t.Fatalf("css plain: enc=%q body=%q", rec.Header().Get("Content-Encoding"), rec.Body.String())
	}

	// A .js without a .gz copy (below the compression threshold) is still served.
	if rec = get("assets/small-def456.js", "gzip"); rec.Code != http.StatusOK || rec.Body.String() != "1" {
		t.Fatalf("small js: %d %q", rec.Code, rec.Body.String())
	}

	// Files without a content hash keep the short cache.
	if rec = get("img/logo.svg", ""); strings.Contains(rec.Header().Get("Cache-Control"), "immutable") {
		t.Fatalf("unhashed file must not be immutable: %q", rec.Header().Get("Cache-Control"))
	}
}
