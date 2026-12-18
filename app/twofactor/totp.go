// Package twofactor implements the optional second login factor: time-based
// one-time codes (TOTP, RFC 6238) and single-use recovery codes.
package twofactor

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha1" //nolint:gosec // RFC 6238 default, the only one every app supports
	"crypto/subtle"
	"encoding/base32"
	"encoding/binary"
	"fmt"
	"net/url"
	"strings"
	"time"
)

const (
	digits     = 6
	period     = 30 // seconds
	skew       = 1  // accepted steps before and after the current one
	secretSize = 20 // bytes, as recommended by RFC 4226
)

var b32 = base32.StdEncoding.WithPadding(base32.NoPadding)

func randomBase32(size int) (string, error) {
	b := make([]byte, size)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return b32.EncodeToString(b), nil
}

func hotp(key []byte, step int64) string {
	var msg [8]byte
	binary.BigEndian.PutUint64(msg[:], uint64(step)) //nolint:gosec // steps are positive
	mac := hmac.New(sha1.New, key)
	mac.Write(msg[:])
	sum := mac.Sum(nil)
	off := sum[len(sum)-1] & 0x0f
	v := binary.BigEndian.Uint32(sum[off:off+4]) & 0x7fffffff
	return fmt.Sprintf("%0*d", digits, v%1000000)
}

// matchStep returns the time step code is valid for, or 0 if it is not valid
// at now. Steps up to and including after were already used and are refused,
// so that an observed code cannot be replayed.
func matchStep(secret, code string, now time.Time, after int64) int64 {
	key, err := b32.DecodeString(secret)
	if err != nil || len(key) == 0 || len(code) != digits {
		return 0
	}
	current := now.Unix() / period
	var found int64
	for step := current - skew; step <= current+skew; step++ {
		ok := subtle.ConstantTimeCompare([]byte(hotp(key, step)), []byte(code)) == 1
		if ok && step > after {
			found = step
		}
	}
	return found
}

// URI returns the otpauth:// address that authenticator apps read from the
// QR code.
func URI(issuer, account, secret string) string {
	v := url.Values{}
	v.Set("secret", secret)
	v.Set("issuer", issuer)
	// Some apps show "+" literally, so spaces must be encoded as %20.
	return "otpauth://totp/" + url.PathEscape(issuer+":"+account) + "?" +
		strings.ReplaceAll(v.Encode(), "+", "%20")
}

// Code returns the code an authenticator app shows for secret at t.
func Code(secret string, t time.Time) (string, error) {
	key, err := b32.DecodeString(secret)
	if err != nil {
		return "", err
	}
	return hotp(key, t.Unix()/period), nil
}
