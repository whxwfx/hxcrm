// Package identifier is the single place where usernames, emails and phone numbers are normalized.
// Every code path that reads or writes identifier_claims, user_emails or user_phones must go through it:
// the claim's primary key is only as strong as this normalization.
package identifier

import (
	"crypto/hmac"
	"crypto/sha256"
	"errors"
	"net/mail"
	"regexp"
	"strings"

	"golang.org/x/text/unicode/norm"
)

var (
	usernameRe = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]{2,63}$`)
	phoneRe    = regexp.MustCompile(`^\+[1-9][0-9]{6,14}$`)
	phoneStrip = strings.NewReplacer(" ", "", "-", "", "(", "", ")", "", ".", "")
)

// Kind is the normalized identifier class. Values match the identity claim kinds.
type Kind string

const (
	Username Kind = "username"
	Email    Kind = "email"
	Phone    Kind = "phone"
)

func invalid(reason string) error { return errors.New(reason) }

// NormalizeUsername applies NFKC, trims, lower-cases and restricts to [a-z0-9._-] (3-64 chars) so look-alike
// Unicode names cannot be registered.
func NormalizeUsername(raw string) (string, error) {
	s := strings.ToLower(norm.NFKC.String(strings.TrimSpace(raw)))
	if !usernameRe.MatchString(s) {
		return "", invalid("invalid_username")
	}

	return s, nil
}

// NormalizeEmail trims, applies NFKC and lower-cases the whole address, and requires a plain ASCII
// addr-spec. Plus-tags are kept (stripping them could merge distinct mailboxes). IDN domains must be
// supplied in punycode.
func NormalizeEmail(raw string) (string, error) {
	s := strings.ToLower(norm.NFKC.String(strings.TrimSpace(raw)))
	if s == "" || len(s) > 254 || !isASCII(s) || strings.Count(s, "@") != 1 {
		return "", invalid("invalid_email")
	}
	addr, err := mail.ParseAddress(s)
	if err != nil || addr.Name != "" || addr.Address != s {
		return "", invalid("invalid_email")
	}
	at := strings.IndexByte(s, '@')
	local, domain := s[:at], s[at+1:]
	if local == "" || len(local) > 64 || !strings.Contains(domain, ".") ||
		strings.HasPrefix(domain, ".") || strings.HasSuffix(domain, ".") {
		return "", invalid("invalid_email")
	}
	return s, nil
}

// NormalizePhone accepts an international number with a leading '+' and returns E.164.
// National formats without a country code are rejected until a default-region policy is added.
func NormalizePhone(raw string) (string, error) {
	s := phoneStrip.Replace(norm.NFKC.String(strings.TrimSpace(raw)))
	if !phoneRe.MatchString(s) {
		return "", invalid("invalid_phone")
	}
	return s, nil
}

func isASCII(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] > 0x7f {
			return false
		}
	}
	return true
}

// Hash returns HMAC-SHA256(key, kind ":" normalized), so raw identifiers
// never reach the audit tables and the hashes cannot be rainbow-tabled without the key.
func Hash(key []byte, kind, normalized string) []byte {
	m := hmac.New(sha256.New, key)
	m.Write([]byte(kind))
	m.Write([]byte{':'})
	m.Write([]byte(normalized))
	return m.Sum(nil)
}

// Classify decides what kind of identifier a login/reset input is and normalizes it:
// contains '@' -> email, starts with '+' -> phone, otherwise username.
func Classify(raw string) (Kind, string, error) {
	t := strings.TrimSpace(norm.NFKC.String(raw))
	switch {
	case strings.Contains(t, "@"):
		v, err := NormalizeEmail(t)
		return Email, v, err
	case strings.HasPrefix(t, "+"):
		v, err := NormalizePhone(t)
		return Phone, v, err
	default:
		v, err := NormalizeUsername(t)
		return Username, v, err
	}
}
