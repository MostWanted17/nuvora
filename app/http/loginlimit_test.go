package fbhttp

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	fbAuth "nuvora/auth"
	"nuvora/settings"
	"nuvora/users"
)

func TestLoginLimiterBlocksAfterFailures(t *testing.T) {
	l := newLoginLimiter(3, 10*time.Second, time.Minute)
	now := time.Now()
	for i := 0; i < 3; i++ {
		if w := l.wait("ana", now); w != 0 {
			t.Fatalf("attempt %d blocked early: %v", i, w)
		}
		l.fail("ana", now)
	}
	if w := l.wait("ana", now); w != 10*time.Second {
		t.Fatalf("first block: got %v, want 10s", w)
	}
	l.fail("ana", now)
	if w := l.wait("ana", now); w != 20*time.Second {
		t.Fatalf("second block doubles: got %v, want 20s", w)
	}
	for i := 0; i < 10; i++ {
		l.fail("ana", now)
	}
	if w := l.wait("ana", now); w != time.Minute {
		t.Fatalf("block is capped: got %v, want 1m", w)
	}
	if w := l.wait("ana", now.Add(2*time.Minute)); w != 0 {
		t.Fatalf("block expires: got %v", w)
	}
	if w := l.wait("bruno", now); w != 0 {
		t.Fatalf("other keys unaffected: %v", w)
	}
	l.success("ana")
	if w := l.wait("ana", now); w != 0 {
		t.Fatalf("success clears: %v", w)
	}
}

func TestLoginHandlerRateLimitsPerUser(t *testing.T) {
	prevUser, prevIP := loginUserLimiter, loginIPLimiter
	loginUserLimiter = newLoginLimiter(3, time.Minute, time.Minute)
	loginIPLimiter = newLoginLimiter(1000, time.Minute, time.Minute)
	t.Cleanup(func() { loginUserLimiter, loginIPLimiter = prevUser, prevIP })

	st := emptyStorage(t)
	set, _ := st.Settings.Get()
	set.AuthMethod = fbAuth.MethodJSONAuth
	if err := st.Settings.Save(set); err != nil {
		t.Fatal(err)
	}
	if err := st.Auth.Save(&fbAuth.JSONAuth{}); err != nil {
		t.Fatal(err)
	}
	hash, _ := users.ValidateAndHashPwd("palavra-certa-123", 12)
	if err := st.Users.Save(&users.User{Username: "ana", Password: hash, Scope: "."}); err != nil {
		t.Fatal(err)
	}

	login := func(user, pwd, ip string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, "/api/login",
			strings.NewReader(`{"username":"`+user+`","password":"`+pwd+`"}`))
		req.RemoteAddr = ip + ":1234"
		rec := httptest.NewRecorder()
		handle(loginHandler(time.Hour), "", st, &settings.Server{}).ServeHTTP(rec, req)
		return rec
	}

	for i := 0; i < 3; i++ {
		if rec := login("ana", "errada", "10.0.0.1"); rec.Code != http.StatusForbidden {
			t.Fatalf("wrong password %d: got %d, want 403", i, rec.Code)
		}
	}
	// Blocked now, even with the right password and from another IP.
	rec := login("ANA", "palavra-certa-123", "10.0.0.2")
	if rec.Code != http.StatusTooManyRequests || rec.Header().Get("Retry-After") == "" {
		t.Fatalf("blocked login: got %d retry=%q", rec.Code, rec.Header().Get("Retry-After"))
	}
	// Other users are not affected.
	if rec := login("bruno", "x", "10.0.0.1"); rec.Code != http.StatusForbidden {
		t.Fatalf("other user: got %d, want 403", rec.Code)
	}

	loginUserLimiter.success("ana")
	if rec := login("ana", "palavra-certa-123", "10.0.0.1"); rec.Code != http.StatusOK {
		t.Fatalf("after unblock: got %d", rec.Code)
	}
}
