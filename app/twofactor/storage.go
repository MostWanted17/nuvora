package twofactor

import (
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"strings"
	"sync"
	"time"
)

const (
	recoveryCodes = 10
	recoveryChars = 10 // 50 random bits each
	pendingTTL    = 15 * time.Minute
)

var (
	ErrAlreadyEnabled = errors.New("two-factor authentication is already enabled")
	ErrNotPending     = errors.New("two-factor setup was not started or has expired")
	ErrInvalidCode    = errors.New("invalid code")
)

// Record is the second factor of a user. It is deliberately kept apart from
// users.User, which is sent to the browser and overwritten by user edits.
//
// Note: storm persists records with encoding/json, so every stored field
// needs a JSON name.
type Record struct {
	UserID    uint     `storm:"id" json:"userId"`
	Enabled   bool     `json:"enabled"`
	Secret    string   `json:"secret"`
	LastStep  int64    `json:"lastStep"`
	Recovery  []string `json:"recovery"` // SHA-256 of the unused recovery codes
	Pending   string   `json:"pending"`  // secret being set up, not active yet
	PendingAt int64    `json:"pendingAt"`
}

// Backend persists records. Get returns nil when the user has none.
type Backend interface {
	Get(userID uint) (*Record, error)
	Save(r *Record) error
	Delete(userID uint) error
}

// Storage manages the second factor of every user.
type Storage struct {
	back Backend
	// mux makes "check the code, then mark it as used" atomic: otherwise two
	// simultaneous requests could both use the same code.
	mux sync.Mutex
}

// NewStorage creates a two-factor storage from a backend.
func NewStorage(back Backend) *Storage {
	return &Storage{back: back}
}

// Status reports whether the user has a second factor and how many recovery
// codes are left.
func (s *Storage) Status(userID uint) (enabled bool, recoveryLeft int, err error) {
	r, err := s.back.Get(userID)
	if err != nil || r == nil || !r.Enabled {
		return false, 0, err
	}
	return true, len(r.Recovery), nil
}

// Begin creates a new secret, which only becomes active with Confirm.
func (s *Storage) Begin(userID uint, now time.Time) (string, error) {
	s.mux.Lock()
	defer s.mux.Unlock()

	r, err := s.back.Get(userID)
	if err != nil {
		return "", err
	}
	if r != nil && r.Enabled {
		return "", ErrAlreadyEnabled
	}
	secret, err := randomBase32(secretSize)
	if err != nil {
		return "", err
	}
	return secret, s.back.Save(&Record{UserID: userID, Pending: secret, PendingAt: now.Unix()})
}

// Confirm activates the pending secret, once the user proves that the app
// generates valid codes, and returns the recovery codes. They are only
// available here: the storage keeps just their hashes.
func (s *Storage) Confirm(userID uint, code string, now time.Time) ([]string, error) {
	s.mux.Lock()
	defer s.mux.Unlock()

	r, err := s.back.Get(userID)
	if err != nil {
		return nil, err
	}
	if r != nil && r.Enabled {
		return nil, ErrAlreadyEnabled
	}
	if r == nil || r.Pending == "" || now.Sub(time.Unix(r.PendingAt, 0)) > pendingTTL {
		return nil, ErrNotPending
	}
	step := matchStep(r.Pending, normalize(code), now, 0)
	if step == 0 {
		return nil, ErrInvalidCode
	}

	codes := make([]string, recoveryCodes)
	hashes := make([]string, recoveryCodes)
	for i := range codes {
		raw, err := randomBase32(recoveryChars)
		if err != nil {
			return nil, err
		}
		raw = raw[:recoveryChars]
		codes[i] = strings.ToLower(raw[:recoveryChars/2] + "-" + raw[recoveryChars/2:])
		hashes[i] = hash(raw)
	}
	err = s.back.Save(&Record{UserID: userID, Enabled: true, Secret: r.Pending, LastStep: step, Recovery: hashes})
	if err != nil {
		return nil, err
	}
	return codes, nil
}

// Verify checks a code from the app or a recovery code, and marks it as used.
func (s *Storage) Verify(userID uint, code string, now time.Time) (bool, error) {
	s.mux.Lock()
	defer s.mux.Unlock()

	r, err := s.back.Get(userID)
	if err != nil || r == nil || !r.Enabled {
		return false, err
	}
	code = normalize(code)

	if len(code) == digits {
		step := matchStep(r.Secret, code, now, r.LastStep)
		if step == 0 {
			return false, nil
		}
		r.LastStep = step
		return saved(s.back.Save(r))
	}

	if len(code) != recoveryChars {
		return false, nil
	}
	h := hash(code)
	for i, stored := range r.Recovery {
		if subtle.ConstantTimeCompare([]byte(stored), []byte(h)) == 1 {
			r.Recovery = append(r.Recovery[:i:i], r.Recovery[i+1:]...)
			return saved(s.back.Save(r))
		}
	}
	return false, nil
}

// Remove turns the second factor off and forgets the secret.
func (s *Storage) Remove(userID uint) error {
	s.mux.Lock()
	defer s.mux.Unlock()
	return s.back.Delete(userID)
}

// saved only accepts a code if marking it as used was stored.
func saved(err error) (bool, error) {
	return err == nil, err
}

func normalize(code string) string {
	return strings.ToUpper(strings.NewReplacer(" ", "", "-", "").Replace(strings.TrimSpace(code)))
}

func hash(code string) string {
	sum := sha256.Sum256([]byte(code))
	return hex.EncodeToString(sum[:])
}
