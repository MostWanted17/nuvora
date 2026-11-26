package fbhttp

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"

	fberrors "nuvora/errors"
	"nuvora/storage"
	"nuvora/users"
)

// Configuração inicial: enquanto não existir nenhum utilizador, a NUVORA
// mostra um ecrã para criar o primeiro administrador. Para que quem chegar
// primeiro ao servidor não o possa reclamar, o pedido exige um código de
// configuração de uso único, escrito nos registos do servidor no arranque.

var setupState struct {
	sync.Mutex
	code string
}

// setupCodeAlphabet avoids look-alike characters (0/O, 1/I/L).
const setupCodeAlphabet = "ABCDEFGHJKMNPQRSTUVWXYZ23456789"

// NewSetupCode returns a random code formatted as XXXX-XXXX-XXXX.
func NewSetupCode() (string, error) {
	b := make([]byte, 12)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	var sb strings.Builder
	for i, c := range b {
		if i > 0 && i%4 == 0 {
			sb.WriteByte('-')
		}
		sb.WriteByte(setupCodeAlphabet[int(c)%len(setupCodeAlphabet)])
	}
	return sb.String(), nil
}

// EnableSetup turns on the first-run setup with the given code when the
// store has no users yet. It returns whether setup is now required.
func EnableSetup(st *storage.Storage, code string) (bool, error) {
	empty, err := noUsers(st)
	if err != nil || !empty {
		return false, err
	}
	setupState.Lock()
	setupState.code = code
	setupState.Unlock()
	return true, nil
}

func noUsers(st *storage.Storage) (bool, error) {
	list, err := st.Users.Gets("", false)
	if errors.Is(err, fberrors.ErrNotExist) {
		return true, nil
	}
	if err != nil {
		return false, err
	}
	return len(list) == 0, nil
}

func setupRequired(st *storage.Storage) bool {
	setupState.Lock()
	enabled := setupState.code != ""
	setupState.Unlock()
	if !enabled {
		return false
	}
	empty, err := noUsers(st)
	return err == nil && empty
}

var setupGetHandler = func(w http.ResponseWriter, r *http.Request, d *data) (int, error) {
	return renderJSON(w, r, map[string]bool{"required": setupRequired(d.store)})
}

type setupBody struct {
	Code     string `json:"code"`
	Username string `json:"username"`
	Password string `json:"password"`
}

func normalizeSetupCode(c string) string {
	return strings.ToUpper(strings.NewReplacer("-", "", " ", "").Replace(strings.TrimSpace(c)))
}

func setupPostHandler(tokenExpireTime time.Duration) handleFunc {
	return func(w http.ResponseWriter, r *http.Request, d *data) (int, error) {
		if r.Body == nil {
			return http.StatusBadRequest, fberrors.ErrEmptyRequest
		}
		r.Body = http.MaxBytesReader(w, r.Body, maxAuthBodySize)
		var body setupBody
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			return http.StatusBadRequest, nil
		}

		// One setup at a time: the "no users yet" check and the creation of
		// the administrator must not interleave.
		setupState.Lock()
		defer setupState.Unlock()

		if setupState.code == "" {
			return http.StatusNotFound, nil
		}
		empty, err := noUsers(d.store)
		if err != nil {
			return http.StatusInternalServerError, err
		}
		if !empty {
			setupState.code = ""
			return http.StatusConflict, nil
		}

		want := normalizeSetupCode(setupState.code)
		got := normalizeSetupCode(body.Code)
		if subtle.ConstantTimeCompare([]byte(want), []byte(got)) != 1 {
			// Slow down guessing; the code has ~59 bits of entropy anyway.
			time.Sleep(time.Second)
			log.Printf("Configuração inicial: código inválido de %s", r.RemoteAddr)
			return http.StatusForbidden, nil
		}

		username := strings.TrimSpace(body.Username)
		if username == "" {
			return http.StatusBadRequest, nil
		}
		hash, err := users.ValidateAndHashPwd(body.Password, d.settings.MinimumPasswordLength)
		if err != nil {
			return http.StatusBadRequest, err
		}

		user := &users.User{Username: username, Password: hash}
		d.settings.Defaults.Apply(user)
		user.Perm.Admin = true
		if err := d.store.Users.Save(user); err != nil {
			return http.StatusInternalServerError, err
		}

		setupState.code = "" // the code is single-use
		log.Printf("Configuração inicial concluída: administrador '%s' criado", username)
		return printToken(w, r, d, user, tokenExpireTime)
	}
}
