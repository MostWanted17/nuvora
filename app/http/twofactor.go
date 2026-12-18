package fbhttp

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/tomasen/realip"

	fbAuth "nuvora/auth"
	"nuvora/twofactor"
	"nuvora/users"
)

const (
	twoFactorIssuer = "NUVORA"

	// otpRequired is the body of the login response (401) when the password is
	// right and the code is missing. The frontend then asks for the code.
	otpRequired = "otp_required"
)

type twoFactorBody struct {
	CurrentPassword string `json:"current_password"`
	Code            string `json:"code"`
}

// twoFactorApplies reports whether NUVORA itself checks the credentials. With
// proxy authentication the identity provider is responsible for the factors.
func twoFactorApplies(d *data) bool {
	return d.settings.AuthMethod == fbAuth.MethodJSONAuth || d.settings.AuthMethod == fbAuth.MethodHookAuth
}

// withTwoFactor limits fn to users that can manage their own second factor and
// decodes the request body into d.raw. Wrong passwords and codes count towards
// the login limits, so a stolen session cannot be used to guess them.
func withTwoFactor(fn handleFunc) handleFunc {
	return withUser(func(w http.ResponseWriter, r *http.Request, d *data) (int, error) {
		// A locked password usually means an account shared by several people.
		if d.settings.AuthMethod != fbAuth.MethodJSONAuth || (d.user.LockPassword && !d.user.Perm.Admin) {
			return http.StatusForbidden, nil
		}

		body := &twoFactorBody{}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxAuthBodySize)).Decode(body); err != nil {
			return http.StatusBadRequest, nil
		}
		d.raw = body

		key := loginUserKey(d.user.Username)
		if wait := loginUserLimiter.wait(key, time.Now()); wait > 0 {
			w.Header().Set("Retry-After", strconv.Itoa(int(wait.Seconds())+1))
			return http.StatusTooManyRequests, nil
		}

		status, err := fn(w, r, d)
		if status == http.StatusForbidden {
			loginUserLimiter.fail(key, time.Now())
		}
		return status, err
	})
}

var twoFactorGetHandler = withUser(func(w http.ResponseWriter, r *http.Request, d *data) (int, error) {
	enabled, left, err := d.store.TwoFactor.Status(d.user.ID)
	if err != nil {
		return http.StatusInternalServerError, err
	}
	return renderJSON(w, r, map[string]interface{}{"enabled": enabled, "recoveryLeft": left})
})

var twoFactorSetupHandler = withTwoFactor(func(w http.ResponseWriter, r *http.Request, d *data) (int, error) {
	if !users.CheckPwd(d.raw.(*twoFactorBody).CurrentPassword, d.user.Password) {
		return http.StatusForbidden, nil
	}
	secret, err := d.store.TwoFactor.Begin(d.user.ID, time.Now())
	if errors.Is(err, twofactor.ErrAlreadyEnabled) {
		return http.StatusConflict, err
	}
	if err != nil {
		return http.StatusInternalServerError, err
	}
	w.Header().Set("Cache-Control", "no-store")
	return renderJSON(w, r, map[string]string{
		"secret": secret,
		"uri":    twofactor.URI(twoFactorIssuer, d.user.Username, secret),
	})
})

func twoFactorEnableHandler(tokenExpireTime time.Duration) handleFunc {
	return withTwoFactor(func(w http.ResponseWriter, r *http.Request, d *data) (int, error) {
		now := time.Now()
		codes, err := d.store.TwoFactor.Confirm(d.user.ID, d.raw.(*twoFactorBody).Code, now)
		switch {
		case errors.Is(err, twofactor.ErrInvalidCode):
			return http.StatusForbidden, nil
		case errors.Is(err, twofactor.ErrAlreadyEnabled), errors.Is(err, twofactor.ErrNotPending):
			return http.StatusConflict, err
		case err != nil:
			return http.StatusInternalServerError, err
		}

		// Sessions opened with the password alone stop working. The browser
		// doing the setup gets a new token, issued just after the cut-off.
		if err := d.store.Sessions.RevokeAll(d.user.ID, now.Unix()); err != nil {
			return http.StatusInternalServerError, err
		}
		token, err := issueToken(d, d.user, tokenExpireTime, now.Add(time.Second))
		if err != nil {
			return http.StatusInternalServerError, err
		}
		log.Printf("Verificação em dois passos activada para %q", d.user.Username)
		w.Header().Set("Cache-Control", "no-store")
		return renderJSON(w, r, map[string]interface{}{"token": token, "recoveryCodes": codes})
	})
}

var twoFactorDisableHandler = withTwoFactor(func(_ http.ResponseWriter, r *http.Request, d *data) (int, error) {
	body := d.raw.(*twoFactorBody)
	if !users.CheckPwd(body.CurrentPassword, d.user.Password) {
		return http.StatusForbidden, nil
	}
	ok, err := d.store.TwoFactor.Verify(d.user.ID, body.Code, time.Now())
	if err != nil {
		return http.StatusInternalServerError, err
	}
	if !ok {
		return http.StatusForbidden, nil
	}
	if err := d.store.TwoFactor.Remove(d.user.ID); err != nil {
		return http.StatusInternalServerError, err
	}
	log.Printf("Verificação em dois passos desactivada para %q de %s", d.user.Username, realip.FromRequest(r))
	return http.StatusNoContent, nil
})
