package auditlog

import (
	"crypto/sha256"
	"encoding/binary"
)

// EventRow is the canonical, PII-minimal projection of a security event used for hashing and shipping.
type EventRow struct {
	ID        string
	TsMicro   int64
	Category  string
	EventType string
	Result    string
	UserID    string
	ActorID   string
	Metadata  string // jsonb text form: deterministic for equal values
}

func appendField(buf []byte, s string) []byte {
	var n [binary.MaxVarintLen64]byte
	l := binary.PutUvarint(n[:], uint64(len(s)))
	buf = append(buf, n[:l]...)
	return append(buf, s...)
}

// canonical length-prefixes every field, so no field value can shift bytes into a neighbour.
func canonical(domain string, fields ...string) []byte {
	buf := []byte(domain)
	for _, f := range fields {
		buf = appendField(buf, f)
	}
	return buf
}

func leafHash(data []byte) []byte {
	h := sha256.New()
	h.Write([]byte{0x00})
	h.Write(data)
	return h.Sum(nil)
}

func nodeHash(l, r []byte) []byte {
	h := sha256.New()
	h.Write([]byte{0x01})
	h.Write(l)
	h.Write(r)
	return h.Sum(nil)
}

func (e EventRow) Leaf(domain string) []byte {
	var ts [8]byte
	binary.BigEndian.PutUint64(ts[:], uint64(e.TsMicro))
	return leafHash(canonical(domain, e.ID, string(ts[:]), e.Category, e.EventType, e.Result, e.UserID, e.ActorID, e.Metadata))
}

// MerkleRoot computes the root over already hashed leaves (RFC 6962 style domain separation; an odd node is promoted).
// The root of an empty window is SHA-256 of the empty string, so empty windows are sealed too (proof of continuity).
func MerkleRoot(leaves [][]byte) []byte {
	if len(leaves) == 0 {
		s := sha256.Sum256(nil)
		return s[:]
	}
	level := leaves
	for len(level) > 1 {
		next := make([][]byte, 0, (len(level)+1)/2)
		for i := 0; i < len(level); i += 2 {
			if i+1 == len(level) {
				next = append(next, level[i])
			} else {
				next = append(next, nodeHash(level[i], level[i+1]))
			}
		}
		level = next
	}
	return level[0]
}
