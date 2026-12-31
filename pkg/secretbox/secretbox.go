// Package secretbox encrypts small secrets (TOTP seeds) with AES-256-GCM under a keyring that supports rotation.
// Keys come from a KMS / secret store at start-up; the database only ever sees ciphertext and a key id.
package secretbox

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"errors"
	"fmt"
)

type KeyRing struct {
	activeID string
	keys     map[string][]byte
}

// NewKeyRing builds a keyring. Every key must be 32 bytes; activeID selects the key used for new encryptions, the others
// remain available for decryption until their data has been re-encrypted.
func NewKeyRing(activeID string, keys map[string][]byte) (*KeyRing, error) {
	if _, ok := keys[activeID]; !ok {
		return nil, errors.New("secretbox: active key id is not in the keyring")
	}
	cp := make(map[string][]byte, len(keys))
	for id, k := range keys {
		if len(k) != 32 {
			return nil, fmt.Errorf("secretbox: key %q must be 32 bytes", id)
		}
		cp[id] = append([]byte(nil), k...)
	}
	return &KeyRing{activeID: activeID, keys: cp}, nil
}

func (k *KeyRing) gcm(id string) (cipher.AEAD, error) {
	key, ok := k.keys[id]
	if !ok {
		return nil, fmt.Errorf("secretbox: unknown key id %q", id)
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(block)
}

// Seal returns nonce||ciphertext and the key id used. aad is authenticated but not stored: bind it to the owner (user id
// and factor id) so a ciphertext copied to another row fails to decrypt.
func (k *KeyRing) Seal(plain, aad []byte) ([]byte, string, error) {
	g, err := k.gcm(k.activeID)
	if err != nil {
		return nil, "", err
	}
	nonce := make([]byte, g.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return nil, "", err
	}
	return g.Seal(nonce, nonce, plain, aad), k.activeID, nil
}

func (k *KeyRing) Open(ct []byte, keyID string, aad []byte) ([]byte, error) {
	g, err := k.gcm(keyID)
	if err != nil {
		return nil, err
	}
	if len(ct) < g.NonceSize() {
		return nil, errors.New("secretbox: ciphertext too short")
	}
	return g.Open(nil, ct[:g.NonceSize()], ct[g.NonceSize():], aad)
}

// ActiveID reports the key id new data is encrypted with (used by re-encryption jobs).
func (k *KeyRing) ActiveID() string { return k.activeID }
