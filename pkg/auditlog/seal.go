package auditlog

import (
	"crypto/sha256"
	"time"
)

// SealHash binds everything a seal asserts: category, position in the chain, window, event count, root and the
// previous seal.
func SealHash(domain, category string, seq int64, start, end time.Time, count int64, root, prev []byte) []byte {
	var b []byte
	b = append(b, domain...)
	for _, f := range []string{category, itoa(seq), itoa(start.UTC().UnixMicro()), itoa(end.UTC().UnixMicro()), itoa(count), string(root), string(prev)} {
		b = appendField(b, f)
	}
	s := sha256.Sum256(b)
	return s[:]
}

func itoa(n int64) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var d [20]byte
	i := len(d)
	for n > 0 {
		i--
		d[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		d[i] = '-'
	}
	return string(d[i:])
}
