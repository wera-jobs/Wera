package auth

import (
	"encoding/base32"
	"strings"
	"testing"
	"time"
)

// RFC 6238 appendix B, SHA1 rows (the 8-digit codes' last six digits).
func TestTOTPCodeRFCVectors(t *testing.T) {
	secret := base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString([]byte("12345678901234567890"))
	for unix, want := range map[int64]string{59: "287082", 1111111109: "081804", 1234567890: "005924", 2000000000: "279037"} {
		got, err := TOTPCode(secret, TOTPStep(time.Unix(unix, 0)))
		if err != nil || got != want {
			t.Errorf("t=%d: %s %v, want %s", unix, got, err, want)
		}
	}
}

func TestVerifyTOTP(t *testing.T) {
	secret, err := NewTOTPSecret()
	if err != nil {
		t.Fatal(err)
	}
	now := time.Unix(1_800_000_000, 0)
	step := TOTPStep(now)
	code, _ := TOTPCode(secret, step)
	if got, ok := VerifyTOTP(secret, code, now, 0); !ok || got != step {
		t.Fatalf("current code refused")
	}
	if _, ok := VerifyTOTP(secret, code, now, step); ok {
		t.Error("a code was accepted twice")
	}
	late, _ := TOTPCode(secret, step-1)
	if _, ok := VerifyTOTP(secret, late, now, 0); !ok {
		t.Error("a code one step late was refused")
	}
	old, _ := TOTPCode(secret, step-3)
	if _, ok := VerifyTOTP(secret, old, now, 0); ok {
		t.Error("a code three steps old was accepted")
	}
	if _, ok := VerifyTOTP(secret, "12345", now, 0); ok {
		t.Error("a short code was accepted")
	}
	if u := TOTPURI(secret, "Wera Admin", "a@b.com"); !strings.HasPrefix(u, "otpauth://totp/Wera%20Admin:a@b.com?") || !strings.Contains(u, "secret="+secret) {
		t.Errorf("uri %s", u)
	}
}
