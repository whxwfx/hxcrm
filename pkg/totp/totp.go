// Package totp generates authenticator secrets and checks codes without storing them.
package totp

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base32"
	"strings"
	"time"

	"github.com/pquerna/otp"
	"github.com/pquerna/otp/hotp"
	otpTotp "github.com/pquerna/otp/totp"
)

const (
	// Period is the RFC 6238 step, 30 seconds.
	Period = 30
	// RecoveryCodeCount is how many single-use codes one enrollment issues.
	RecoveryCodeCount = 10
)

func GenerateKey(issuer, account string) (*otp.Key, error) {
	if account == "" {
		account = "account"
	}
	return otpTotp.Generate(otpTotp.GenerateOpts{Issuer: issuer, AccountName: account, Period: Period, SecretSize: 20,
		Digits: otp.DigitsSix, Algorithm: otp.AlgorithmSHA1})
}

func normalizeDigits(s string) string {
	return strings.NewReplacer(" ", "", "-", "").Replace(strings.TrimSpace(s))
}

// MatchStep checks code against the steps cur-window..cur+window (RFC 6238, 30 s, 6 digits, HMAC-SHA1 for authenticator-app
// compatibility) and returns the matching step. It always evaluates every candidate step; the caller must then record
// the step with a compare-and-set so the same code can never succeed twice.
func MatchStep(secret, code string, now time.Time, window int) (int64, bool) {
	code = normalizeDigits(code)
	if len(code) != 6 {
		return 0, false
	}
	cur := now.Unix() / Period
	var found int64
	ok := false
	for d := -window; d <= window; d++ {
		step := cur + int64(d)
		if step < 0 {
			continue
		}
		want, err := hotp.GenerateCodeCustom(secret, uint64(step), hotp.ValidateOpts{Digits: otp.DigitsSix, Algorithm: otp.AlgorithmSHA1})
		if err != nil {
			continue
		}
		if subtle.ConstantTimeCompare([]byte(want), []byte(code)) == 1 {
			found, ok = step, true
		}
	}
	return found, ok
}

var b32 = base32.StdEncoding.WithPadding(base32.NoPadding)

// NewRecoveryCode returns a code with 80 bits of entropy formatted XXXX-XXXX-XXXX-XXXX.
func NewRecoveryCode() (string, error) {
	buf := make([]byte, 10)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	s := b32.EncodeToString(buf) // 16 characters
	return s[0:4] + "-" + s[4:8] + "-" + s[8:12] + "-" + s[12:16], nil
}

// NormalizeRecovery strips dashes and spaces and upper-cases a recovery code.
func NormalizeRecovery(s string) string {
	return strings.ToUpper(strings.NewReplacer("-", "", " ", "").Replace(strings.TrimSpace(s)))
}
