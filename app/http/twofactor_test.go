package fbhttp

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	fbAuth "nuvora/auth"
	"nuvora/settings"
	"nuvora/storage"
	"nuvora/twofactor"
	"nuvora/users"
)

const tfPassword = "uma-palavra-passe-longa"

func tfStorage(t *testing.T) *storage.Storage {
	t.Helper()
	st := emptyStorage(t)
	if err := st.Settings.Save(&settings.Settings{Key: []byte("k"), AuthMethod: fbAuth.MethodJSONAuth}); err != nil {
		t.Fatal(err)
	}
	if err := st.Auth.Save(&fbAuth.JSONAuth{}); err != nil {
		t.Fatal(err)
	}
	pwd, err := users.HashPwd(tfPassword)
	if err != nil {
		t.Fatal(err)
	}
	if err := st.Users.Save(&users.User{Username: t.Name(), Password: pwd}); err != nil {
		t.Fatal(err)
	}
	loginUserLimiter.success(loginUserKey(t.Name()))
	t.Cleanup(func() { loginUserLimiter.success(loginUserKey(t.Name())) })
	return st
}

// tfEnable turns 2FA on as if it had been done two minutes ago, so that the
// current code is still unused.
func tfEnable(t *testing.T, st *storage.Storage) (secret string, recovery []string) {
	t.Helper()
	past := time.Now().Add(-2 * time.Minute)
	secret, err := st.TwoFactor.Begin(1, past)
	if err != nil {
		t.Fatal(err)
	}
	recovery, err = st.TwoFactor.Confirm(1, tfCode(t, secret, past), past)
	if err != nil {
		t.Fatal(err)
	}
	return secret, recovery
}

func tfCode(t *testing.T, secret string, at time.Time) string {
	t.Helper()
	code, err := twofactor.Code(secret, at)
	if err != nil {
		t.Fatal(err)
	}
	return code
}

func tfWrong(t *testing.T, secret string) string {
	t.Helper()
	valid := map[string]bool{}
	for i := -3; i <= 3; i++ {
		valid[tfCode(t, secret, time.Now().Add(time.Duration(i)*30*time.Second))] = true
	}
	for _, c := range []string{"000000", "111111", "222222", "333333", "444444", "555555", "666666", "777777"} {
		if !valid[c] {
			return c
		}
	}
	return "888888"
}

func tfDo(st *storage.Storage, fn handleFunc, token string, body map[string]string) *httptest.ResponseRecorder {
	raw, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(string(raw)))
	if token != "" {
		req.Header.Set("X-Auth", token)
	}
	rec := httptest.NewRecorder()
	handle(fn, "", st, &settings.Server{}).ServeHTTP(rec, req)
	return rec
}

func tfLogin(t *testing.T, st *storage.Storage, password, otp string) *httptest.ResponseRecorder {
	t.Helper()
	return tfDo(st, loginHandler(time.Hour), "", map[string]string{"username": t.Name(), "password": password, "otp": otp})
}

func TestLoginWithoutTwoFactorIsUnchanged(t *testing.T) {
	st := tfStorage(t)
	if rec := tfLogin(t, st, tfPassword, ""); rec.Code != http.StatusOK || strings.Count(rec.Body.String(), ".") != 2 {
		t.Fatalf("got %d %q", rec.Code, rec.Body.String())
	}
	// A setup that was started but not confirmed must not lock anyone out.
	if _, err := st.TwoFactor.Begin(1, time.Now()); err != nil {
		t.Fatal(err)
	}
	if rec := tfLogin(t, st, tfPassword, ""); rec.Code != http.StatusOK {
		t.Fatalf("pending setup blocked the login: %d", rec.Code)
	}
}

func TestLoginRequiresCode(t *testing.T) {
	st := tfStorage(t)
	secret, _ := tfEnable(t, st)

	rec := tfLogin(t, st, tfPassword, "")
	if rec.Code != http.StatusUnauthorized || rec.Body.String() != otpRequired {
		t.Fatalf("no code: %d %q", rec.Code, rec.Body.String())
	}
	// The password is checked first: nobody learns that 2FA is on without it.
	if rec := tfLogin(t, st, "errada", ""); rec.Code != http.StatusForbidden {
		t.Fatalf("wrong password: %d", rec.Code)
	}
	code := tfCode(t, secret, time.Now())
	if rec := tfLogin(t, st, "errada", code); rec.Code != http.StatusForbidden {
		t.Fatalf("wrong password, right code: %d", rec.Code)
	}
	if rec := tfLogin(t, st, tfPassword, tfWrong(t, secret)); rec.Code != http.StatusForbidden {
		t.Fatalf("wrong code: %d", rec.Code)
	}
	if rec := tfLogin(t, st, tfPassword, code[:3]+" "+code[3:]); rec.Code != http.StatusOK {
		t.Fatalf("right code: %d", rec.Code)
	}
	if rec := tfLogin(t, st, tfPassword, code); rec.Code != http.StatusForbidden {
		t.Fatalf("code accepted twice: %d", rec.Code)
	}
}

func TestRecoveryCodesWorkOnce(t *testing.T) {
	st := tfStorage(t)
	_, recovery := tfEnable(t, st)
	if len(recovery) != 10 {
		t.Fatalf("got %d recovery codes", len(recovery))
	}
	if rec := tfLogin(t, st, tfPassword, recovery[3]); rec.Code != http.StatusOK {
		t.Fatalf("recovery code: %d", rec.Code)
	}
	if rec := tfLogin(t, st, tfPassword, recovery[3]); rec.Code != http.StatusForbidden {
		t.Fatalf("recovery code accepted twice: %d", rec.Code)
	}
	if rec := tfLogin(t, st, tfPassword, strings.ToUpper(recovery[4])); rec.Code != http.StatusOK {
		t.Fatalf("other recovery code: %d", rec.Code)
	}
	if _, left, _ := st.TwoFactor.Status(1); left != 8 {
		t.Fatalf("%d codes left, want 8", left)
	}
}

// Whoever has the password must not be able to clear the failure count by
// repeating the first step between guesses.
func TestCodeGuessingIsLimited(t *testing.T) {
	st := tfStorage(t)
	secret, _ := tfEnable(t, st)
	wrong := tfWrong(t, secret)
	for i := range 5 {
		if rec := tfLogin(t, st, tfPassword, wrong); rec.Code != http.StatusForbidden {
			t.Fatalf("guess %d: %d", i, rec.Code)
		}
		if i < 4 {
			tfLogin(t, st, tfPassword, "")
		}
	}
	if rec := tfLogin(t, st, tfPassword, tfCode(t, secret, time.Now())); rec.Code != http.StatusTooManyRequests {
		t.Fatalf("after 5 wrong codes: %d, want 429", rec.Code)
	}
}

func TestCodeCannotBeUsedByTwoRequests(t *testing.T) {
	st := tfStorage(t)
	secret, _ := tfEnable(t, st)
	now := time.Now()
	code := tfCode(t, secret, now)
	var wg sync.WaitGroup
	var mu sync.Mutex
	accepted := 0
	for range 20 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if ok, _ := st.TwoFactor.Verify(1, code, now); ok {
				mu.Lock()
				accepted++
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	if accepted != 1 {
		t.Fatalf("accepted %d times, want 1", accepted)
	}
}

func TestEnableAndDisableTwoFactor(t *testing.T) {
	st := tfStorage(t)
	old := signTokenAt(t, users.Permissions{}, []byte("k"), "old", time.Now().Add(-time.Minute))

	if rec := tfDo(st, twoFactorSetupHandler, "", nil); rec.Code != http.StatusUnauthorized {
		t.Fatalf("setup without a session: %d", rec.Code)
	}
	if rec := tfDo(st, twoFactorSetupHandler, old, map[string]string{"current_password": "errada"}); rec.Code != http.StatusForbidden {
		t.Fatalf("setup with a wrong password: %d", rec.Code)
	}
	rec := tfDo(st, twoFactorSetupHandler, old, map[string]string{"current_password": tfPassword})
	var setup struct{ Secret, URI string }
	if err := json.Unmarshal(rec.Body.Bytes(), &setup); err != nil || !strings.Contains(setup.URI, setup.Secret) {
		t.Fatalf("setup: %d %v", rec.Code, err)
	}
	enable := twoFactorEnableHandler(time.Hour)
	if rec := tfDo(st, enable, old, map[string]string{"code": tfWrong(t, setup.Secret)}); rec.Code != http.StatusForbidden {
		t.Fatalf("enable with a wrong code: %d", rec.Code)
	}
	code := tfCode(t, setup.Secret, time.Now())
	rec = tfDo(st, enable, old, map[string]string{"code": code})
	var enabled struct {
		Token         string
		RecoveryCodes []string
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &enabled); err != nil || len(enabled.RecoveryCodes) != 10 {
		t.Fatalf("enable: %d %v", rec.Code, err)
	}

	// Sessions opened with just the password end; the new token works.
	if rec := tfDo(st, twoFactorGetHandler, old, nil); rec.Code != http.StatusUnauthorized {
		t.Fatalf("old session still valid: %d", rec.Code)
	}
	rec = tfDo(st, twoFactorGetHandler, enabled.Token, nil)
	if rec.Code != http.StatusOK || strings.Contains(rec.Body.String(), setup.Secret) {
		t.Fatalf("status: %d", rec.Code)
	}
	// A stolen session cannot replace the second factor.
	if rec := tfDo(st, twoFactorSetupHandler, enabled.Token, map[string]string{"current_password": tfPassword}); rec.Code != http.StatusConflict {
		t.Fatalf("setup while enabled: %d", rec.Code)
	}
	for name, body := range map[string]map[string]string{
		"password only": {"current_password": tfPassword},
		"code only":     {"code": enabled.RecoveryCodes[0]},
		"used code":     {"current_password": tfPassword, "code": code},
	} {
		if rec := tfDo(st, twoFactorDisableHandler, enabled.Token, body); rec.Code != http.StatusForbidden {
			t.Fatalf("disable with %s: %d", name, rec.Code)
		}
	}
	// The wrong attempts above reached the login limit, as they should.
	loginUserLimiter.success(loginUserKey(t.Name()))
	body := map[string]string{"current_password": tfPassword, "code": enabled.RecoveryCodes[0]}
	if rec := tfDo(st, twoFactorDisableHandler, enabled.Token, body); rec.Code != http.StatusNoContent {
		t.Fatalf("disable: %d", rec.Code)
	}
	if rec := tfLogin(t, st, tfPassword, ""); rec.Code != http.StatusOK {
		t.Fatalf("login after disabling: %d", rec.Code)
	}
}

// Editing the account rewrites the whole user record: it must neither expose
// nor turn off the second factor.
func TestUserEditsKeepTwoFactor(t *testing.T) {
	st := tfStorage(t)
	tfEnable(t, st)
	u, err := st.Users.Get("", false, uint(1))
	if err != nil {
		t.Fatal(err)
	}
	if err := st.Users.Update(u); err != nil {
		t.Fatal(err)
	}
	if rec := tfLogin(t, st, tfPassword, ""); rec.Code != http.StatusUnauthorized {
		t.Fatalf("2FA lost after an edit: %d", rec.Code)
	}
}
