package fbhttp

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"nuvora/settings"
	"nuvora/storage"
	"nuvora/users"
)

func chmodDo(st *storage.Storage, token, target, body string) int {
	req := httptest.NewRequest(http.MethodPost, target, strings.NewReader(body))
	req.Header.Set("X-Auth", token)
	rec := httptest.NewRecorder()
	handle(chmodHandler, "/api/chmod", st, &settings.Server{}).ServeHTTP(rec, req)
	return rec.Code
}

func TestUnixToFileMode(t *testing.T) {
	got := unixToFileMode(0o4755)
	if got.Perm() != 0o755 || got&os.ModeSetuid == 0 || got&os.ModeSetgid != 0 {
		t.Fatalf("unixToFileMode(04755) = %v", got)
	}
	if got := unixToFileMode(0o1777); got&os.ModeSticky == 0 {
		t.Fatalf("sticky bit lost: %v", got)
	}
}

func TestChmodHandler(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Unix permissions")
	}
	scope := t.TempDir()
	key := []byte("chmod-test-key")
	admin := users.Permissions{Admin: true, Modify: true, Create: true, Delete: true, Rename: true}
	st := scopedUserStorage(t, scope, admin, key)
	token := signToken(t, admin, key)

	libWriteFile(t, filepath.Join(scope, "a.txt"), "a")
	libWriteFile(t, filepath.Join(scope, "pasta", "sub", "b.txt"), "b")

	mode := func(p string) os.FileMode {
		fi, err := os.Stat(filepath.Join(scope, p))
		if err != nil {
			t.Fatal(err)
		}
		return fi.Mode().Perm()
	}

	if c := chmodDo(st, token, "/api/chmod/a.txt", `{"mode":384}`); c != http.StatusOK {
		t.Fatalf("chmod file: %d", c)
	}
	if m := mode("a.txt"); m != 0o600 {
		t.Fatalf("a.txt mode %o", m)
	}

	// Not recursive: only the folder changes.
	chmodDo(st, token, "/api/chmod/pasta", `{"mode":448}`)
	if mode("pasta") != 0o700 || mode("pasta/sub/b.txt") == 0o700 {
		t.Fatal("non-recursive chmod touched children")
	}

	if c := chmodDo(st, token, "/api/chmod/pasta", `{"mode":488,"recursive":true}`); c != http.StatusOK {
		t.Fatalf("recursive: %d", c)
	}
	for _, p := range []string{"pasta", "pasta/sub", "pasta/sub/b.txt"} {
		if m := mode(p); m != 0o750 {
			t.Fatalf("%s mode %o, want 750", p, m)
		}
	}

	for _, tc := range []struct{ target, body string }{
		{"/api/chmod/a.txt", `{}`},
		{"/api/chmod/a.txt", `{"mode":8192}`},
		{"/api/chmod/a.txt", `nope`},
	} {
		if c := chmodDo(st, token, tc.target, tc.body); c != http.StatusBadRequest {
			t.Errorf("%s %s: %d, want 400", tc.target, tc.body, c)
		}
	}
	if c := chmodDo(st, token, "/api/chmod/", `{"mode":493}`); c != http.StatusForbidden {
		t.Errorf("chmod of the root: %d, want 403", c)
	}
	if c := chmodDo(st, token, "/api/chmod/falta.txt", `{"mode":493}`); c != http.StatusNotFound {
		t.Errorf("missing file: %d, want 404", c)
	}

	// Non-admins cannot change permissions.
	userPerm := users.Permissions{Modify: true}
	ust := scopedUserStorage(t, scope, userPerm, key)
	if c := chmodDo(ust, signToken(t, userPerm, key), "/api/chmod/a.txt", `{"mode":511}`); c != http.StatusForbidden {
		t.Errorf("non-admin: %d, want 403", c)
	}
	if m := mode("a.txt"); m != 0o600 {
		t.Fatalf("non-admin changed mode to %o", m)
	}
}
