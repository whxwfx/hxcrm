package auditlog

import (
	"crypto/ed25519"
	"errors"
)

// Signer signs seals with Ed25519. The seed comes from a secret store, never from the database; the matching
// public keys (by key id) are what verifiers trust, so keys can be rotated by adding a new id.
type Signer struct {
	KeyID string
	priv  ed25519.PrivateKey
}

func NewSigner(keyID string, seed []byte) (*Signer, error) {
	if keyID == "" || len(seed) != ed25519.SeedSize {
		return nil, errors.New("auditlog: key id and a 32-byte seed are required")
	}
	return &Signer{KeyID: keyID, priv: ed25519.NewKeyFromSeed(seed)}, nil
}

func (s *Signer) Sign(msg []byte) []byte { return ed25519.Sign(s.priv, msg) }

func (s *Signer) Public() ed25519.PublicKey { return s.priv.Public().(ed25519.PublicKey) }

// KeyRing maps key ids to trusted public keys.
type KeyRing map[string]ed25519.PublicKey
