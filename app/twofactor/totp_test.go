package twofactor

import (
	"testing"
	"time"
)

// RFC 6238, appendix B (SHA-1), reduced to 6 digits.
func TestRFC6238Vectors(t *testing.T) {
	secret := b32.EncodeToString([]byte("12345678901234567890"))
	for unix, want := range map[int64]string{
		59: "287082", 1111111109: "081804", 1111111111: "050471",
		1234567890: "005924", 2000000000: "279037", 20000000000: "353130",
	} {
		if got := hotp([]byte("12345678901234567890"), unix/period); got != want {
			t.Errorf("T=%d: got %s, want %s", unix, got, want)
		}
		if matchStep(secret, want, time.Unix(unix, 0), 0) == 0 {
			t.Errorf("T=%d: code refused", unix)
		}
	}
}

func TestMatchStepWindowAndReplay(t *testing.T) {
	key := []byte("12345678901234567890")
	secret := b32.EncodeToString(key)
	now := time.Unix(1_800_000_000, 0)
	cur := now.Unix() / period
	for off, want := range map[int64]bool{-2: false, -1: true, 0: true, 1: true, 2: false} {
		if got := matchStep(secret, hotp(key, cur+off), now, 0) != 0; got != want {
			t.Errorf("offset %d: accepted=%v, want %v", off, got, want)
		}
	}
	if matchStep(secret, hotp(key, cur), now, cur) != 0 {
		t.Error("used code accepted again")
	}
	for _, bad := range []string{"", "12345", "1234567", "abcdef"} {
		if matchStep(secret, bad, now, 0) != 0 {
			t.Errorf("%q accepted", bad)
		}
	}
	if matchStep("", hotp(nil, cur), now, 0) != 0 {
		t.Error("empty secret accepted")
	}
}

func TestURI(t *testing.T) {
	want := "otpauth://totp/NUVORA:Ana%20Sousa?issuer=NUVORA&secret=ABC"
	if got := URI("NUVORA", "Ana Sousa", "ABC"); got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}
