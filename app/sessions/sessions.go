// Package sessions keeps the server-side state that makes the otherwise
// stateless JWT sessions revocable: individually revoked tokens (logout,
// renewal) and a per-user cut-off (password change, forced sign-out).
package sessions

import "time"

// RenewGrace is how long a token stays valid after it was renewed, so that
// requests already in flight with the previous token do not fail.
const RenewGrace = 30 * time.Second

// Note: storm persists records with encoding/json, so every stored field
// needs a JSON name.

// Revoked is a token (by its JWT ID) that stops being accepted at RevokedAt.
// The record is only needed until the token would expire anyway.
type Revoked struct {
	ID        string `storm:"id" json:"id"`
	RevokedAt int64  `json:"revokedAt"`
	ExpiresAt int64  `storm:"index" json:"expiresAt"`
}

// Cutoff invalidates every token of a user issued at or before NotBefore.
type Cutoff struct {
	UserID    uint  `storm:"id" json:"userId"`
	NotBefore int64 `json:"notBefore"`
}

// Store persists revocations.
type Store interface {
	// Revoke stops accepting the token id from at on. expiresAt is the token's
	// own expiry, after which the record can be purged.
	Revoke(id string, at, expiresAt int64) error
	// RevokedAt returns when the token id was revoked, or 0 if it was not.
	RevokedAt(id string) (int64, error)
	// RevokeAll invalidates every token of the user issued at or before at.
	RevokeAll(userID uint, at int64) error
	// NotBefore returns the user's cut-off, or 0 if there is none.
	NotBefore(userID uint) (int64, error)
	// PurgeExpired drops revocation records of tokens that have expired.
	PurgeExpired(now int64) (int, error)
}

// IsValid reports whether a token is still accepted, given its JWT ID, the
// user it belongs to and when it was issued (Unix seconds).
func IsValid(s Store, id string, userID uint, issuedAt int64, now time.Time) (bool, error) {
	cut, err := s.NotBefore(userID)
	if err != nil {
		return false, err
	}
	if cut != 0 && issuedAt <= cut {
		return false, nil
	}
	if id == "" {
		return true, nil
	}
	at, err := s.RevokedAt(id)
	if err != nil {
		return false, err
	}
	return at == 0 || now.Unix() < at, nil
}
