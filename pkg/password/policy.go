package password

import (
	"errors"
	"strings"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"

	"github.com/whxwfx/hxgoai-scaffold/pkg/secret"
)

// Policy follows NIST SP 800-63B: length over composition rules, a deny-list, no forced rotation.
// A breached-password check (offline list or k-anonymity API) plugs in later at the same call site.
type Policy struct {
	MinLen int
	MaxLen int
}

func DefaultPolicy() Policy { return Policy{MinLen: 12, MaxLen: 128} }

// A deliberately small built-in list; production deployments should add a real breached-password source.
// common 是长度已经达到下限的口令。更短的会被 too_short 拦住，不必重复收录。
// 这里不联网查询泄露库：口令不能离开进程。部署侧可以在同一 Check 之前再加自己的名单。
var common = map[string]struct{}{
	"password1234": {}, "password12345": {}, "password123456": {}, "123456789012": {}, "1234567890123": {},
	"qwertyuiop12": {}, "qwertyuiop123": {}, "iloveyou1234": {}, "letmein123456": {},
	"passw0rd1234": {}, "administrator": {}, "welcome12345": {}, "changeme1234": {},
	"abcdefghijkl": {}, "111111111111": {}, "000000000000": {},
	"admin1234567": {}, "root12345678": {}, "test12345678": {}, "guest1234567": {},
	"qwerty123456": {}, "1q2w3e4r5t6y": {}, "zxcvbnm12345": {}, "trustno1abcd": {},
	"passwordpassword": {}, "changemechangeme": {}, "letmeinletmein": {},
}

func weak(reason string) error { return errors.New("weak_password:" + reason) }

// Check validates pw. hints are identifiers the password must not contain (username, email local part).
func (p Policy) Check(pw secret.Secret, hints ...string) error {
	s := norm.NFKC.String(pw.Reveal())
	n := utf8.RuneCountInString(s)
	if n < p.MinLen {
		return weak("too_short")
	}
	if n > p.MaxLen {
		return weak("too_long")
	}
	lower := strings.ToLower(s)
	if _, bad := common[lower]; bad {
		return weak("too_common")
	}
	if allSameRune(s) {
		return weak("repetitive")
	}
	for _, h := range hints {
		h = strings.ToLower(strings.TrimSpace(h))
		if len(h) >= 3 && strings.Contains(lower, h) {
			return weak("contains_identifier")
		}
	}
	return nil
}

func allSameRune(s string) bool {
	var first rune
	for i, r := range s {
		if i == 0 {
			first = r
			continue
		}
		if r != first {
			return false
		}
	}
	return true
}
