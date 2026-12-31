package totp_test

import (
	"strings"
	"testing"
	"time"

	otpTotp "github.com/pquerna/otp/totp"

	"github.com/whxwfx/hxgoai-scaffold/pkg/totp"
)

const sampleSecret = "JBSWY3DPEHPK3PXPJBSWY3DPEHPK3PXP"

func codeAt(t *testing.T, at time.Time) string {
	t.Helper()
	c, err := otpTotp.GenerateCode(sampleSecret, at)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestMatchStepWindow(t *testing.T) {
	now := time.Unix(1_700_000_010, 0).UTC()
	cur := now.Unix() / totp.Period
	for delta, want := range map[int]bool{0: true, -1: true, 1: true, -2: false, 2: false} {
		at := time.Unix((cur+int64(delta))*totp.Period+5, 0)
		step, ok := totp.MatchStep(sampleSecret, codeAt(t, at), now, 1)
		if ok != want || (ok && step != cur+int64(delta)) {
			t.Errorf("delta %d: ok=%v step=%d, want ok=%v", delta, ok, step, want)
		}
	}
	c := codeAt(t, now)
	if _, ok := totp.MatchStep(sampleSecret, c[:3]+" "+c[3:], now, 1); !ok {
		t.Error("spaces in the code must be ignored")
	}
	for _, bad := range []string{"", "12345", "1234567", "abcdef"} {
		if _, ok := totp.MatchStep(sampleSecret, bad, now, 1); ok {
			t.Errorf("%q must be rejected", bad)
		}
	}
}

func TestRecoveryCodeFormatAndNormalization(t *testing.T) {
	seen := map[string]bool{}
	for i := 0; i < 50; i++ {
		c, err := totp.NewRecoveryCode()
		if err != nil || len(c) != 19 || strings.Count(c, "-") != 3 {
			t.Fatalf("bad code %q %v", c, err)
		}
		if seen[c] {
			t.Fatal("recovery codes must not repeat")
		}
		seen[c] = true
	}
	if totp.NormalizeRecovery(" ab12-cd34 ef56-gh78 ") != "AB12CD34EF56GH78" {
		t.Fatal("normalization strips dashes/spaces and upper-cases")
	}
}
