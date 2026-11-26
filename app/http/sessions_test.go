package fbhttp

import (
	"net/http"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"nuvora/sessions"
	"nuvora/users"
)

func signTokenAt(t *testing.T, perm users.Permissions, key []byte, id string, issued time.Time) string {
	t.Helper()
	claims := &authToken{
		User: userInfo{ID: 1, Username: "u", Perm: perm},
		RegisteredClaims: jwt.RegisteredClaims{
			ID:        id,
			IssuedAt:  jwt.NewNumericDate(issued),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
		},
	}
	signed, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(key)
	if err != nil {
		t.Fatal(err)
	}
	return signed
}

func TestLogoutRevokesToken(t *testing.T) {
	scope := t.TempDir()
	key := []byte("library-test-key")
	st := scopedUserStorage(t, scope, libPerm, key)
	token := signTokenAt(t, libPerm, key, "tok-1", time.Now().Add(-time.Minute))
	other := signTokenAt(t, libPerm, key, "tok-2", time.Now().Add(-time.Minute))

	if rec := libDo(t, st, token, resourceGetHandler, "", http.MethodGet, "/"); rec.Code != http.StatusOK {
		t.Fatalf("before logout: %d", rec.Code)
	}
	if rec := libDo(t, st, token, logoutHandler, "", http.MethodPost, "/api/logout"); rec.Code != http.StatusNoContent {
		t.Fatalf("logout: %d", rec.Code)
	}
	if rec := libDo(t, st, token, resourceGetHandler, "", http.MethodGet, "/"); rec.Code != http.StatusUnauthorized {
		t.Fatalf("revoked token still accepted: %d", rec.Code)
	}
	// Other sessions of the same user are not affected by this logout.
	if rec := libDo(t, st, other, resourceGetHandler, "", http.MethodGet, "/"); rec.Code != http.StatusOK {
		t.Fatalf("other session was signed out: %d", rec.Code)
	}
}

func TestRenewRevokesPreviousTokenAfterGrace(t *testing.T) {
	scope := t.TempDir()
	key := []byte("library-test-key")
	st := scopedUserStorage(t, scope, libPerm, key)
	token := signTokenAt(t, libPerm, key, "tok-old", time.Now().Add(-time.Minute))

	rec := libDo(t, st, token, renewHandler(time.Hour), "", http.MethodPost, "/api/renew")
	if rec.Code != http.StatusOK || rec.Body.Len() == 0 {
		t.Fatalf("renew: %d", rec.Code)
	}
	// Still accepted during the grace period...
	if rec := libDo(t, st, token, resourceGetHandler, "", http.MethodGet, "/"); rec.Code != http.StatusOK {
		t.Fatalf("old token rejected during grace: %d", rec.Code)
	}
	// ...and refused afterwards: a renewed token cannot be reused.
	ok, err := sessions.IsValid(st.Sessions, "tok-old", 1, time.Now().Add(-time.Minute).Unix(), time.Now().Add(sessions.RenewGrace+time.Second))
	if err != nil || ok {
		t.Fatalf("old token valid after grace: ok=%v err=%v", ok, err)
	}
	// The new token carries its own ID.
	newTok, _, err := jwt.NewParser().ParseUnverified(rec.Body.String(), &authToken{})
	if err != nil || newTok.Claims.(*authToken).ID == "" || newTok.Claims.(*authToken).ID == "tok-old" {
		t.Fatalf("renewed token has no fresh ID: err=%v", err)
	}
}

func TestRevokeAllSignsOutOlderTokens(t *testing.T) {
	scope := t.TempDir()
	key := []byte("library-test-key")
	st := scopedUserStorage(t, scope, libPerm, key)
	old := signTokenAt(t, libPerm, key, "", time.Now().Add(-time.Minute)) // legacy token without ID
	if err := st.Sessions.RevokeAll(1, time.Now().Unix()); err != nil {
		t.Fatal(err)
	}
	if rec := libDo(t, st, old, resourceGetHandler, "", http.MethodGet, "/"); rec.Code != http.StatusUnauthorized {
		t.Fatalf("token issued before the cut-off accepted: %d", rec.Code)
	}
	fresh := signTokenAt(t, libPerm, key, "tok-new", time.Now().Add(2*time.Second))
	if rec := libDo(t, st, fresh, resourceGetHandler, "", http.MethodGet, "/"); rec.Code != http.StatusOK {
		t.Fatalf("token issued after the cut-off rejected: %d", rec.Code)
	}
}

func TestRevocationRecordsArePurged(t *testing.T) {
	st := scopedUserStorage(t, t.TempDir(), libPerm, []byte("k"))
	now := time.Now().Unix()
	_ = st.Sessions.Revoke("gone", now-100, now-10)
	_ = st.Sessions.Revoke("live", now-100, now+3600)
	n, err := st.Sessions.PurgeExpired(now)
	if err != nil || n != 1 {
		t.Fatalf("purged %d, err=%v; want 1", n, err)
	}
	if at, _ := st.Sessions.RevokedAt("live"); at == 0 {
		t.Fatalf("live revocation was purged")
	}
}

func TestTokenOfDeletedUserIsUnauthorized(t *testing.T) {
	st := scopedUserStorage(t, t.TempDir(), libPerm, []byte("k"))
	if err := st.Users.Delete(uint(1)); err != nil {
		t.Fatal(err)
	}
	tok := signTokenAt(t, libPerm, []byte("k"), "tok", time.Now().Add(-time.Minute))
	if rec := libDo(t, st, tok, resourceGetHandler, "", http.MethodGet, "/"); rec.Code != http.StatusUnauthorized {
		t.Fatalf("deleted user's token: got %d, want 401", rec.Code)
	}
}
