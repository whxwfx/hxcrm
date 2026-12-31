package secretbox_test

import (
	"bytes"
	"testing"

	"github.com/whxwfx/hxgoai-scaffold/pkg/secretbox"
)

func key(b byte) []byte { return bytes.Repeat([]byte{b}, 32) }

func TestRoundTripBindingAndRotation(t *testing.T) {
	old, _ := secretbox.NewKeyRing("k1", map[string][]byte{"k1": key(1)})
	ct, id, err := old.Seal([]byte("JBSWY3DPEHPK3PXP"), []byte("user|factor"))
	if err != nil || id != "k1" || bytes.Contains(ct, []byte("JBSWY3DPEHPK3PXP")) {
		t.Fatalf("seal: id=%q err=%v (ciphertext must not contain the plaintext)", id, err)
	}
	if pt, err := old.Open(ct, id, []byte("user|factor")); err != nil || string(pt) != "JBSWY3DPEHPK3PXP" {
		t.Fatalf("open: %q %v", pt, err)
	}
	if _, err := old.Open(ct, id, []byte("other|factor")); err == nil {
		t.Fatal("a ciphertext must be bound to its aad")
	}
	ct2, _, _ := old.Seal([]byte("x"), nil)
	if bytes.Equal(ct[:12], ct2[:12]) {
		t.Fatal("every encryption needs a fresh nonce")
	}

	rotated, _ := secretbox.NewKeyRing("k2", map[string][]byte{"k1": key(1), "k2": key(2)})
	if pt, err := rotated.Open(ct, "k1", []byte("user|factor")); err != nil || string(pt) != "JBSWY3DPEHPK3PXP" {
		t.Fatal("old data stays readable after rotation")
	}
	if _, id, _ := rotated.Seal([]byte("y"), nil); id != "k2" {
		t.Fatalf("new data uses the active key, got %q", id)
	}
	if _, err := old.Open(ct, "nope", nil); err == nil {
		t.Fatal("an unknown key id must fail")
	}
}

func TestKeyValidation(t *testing.T) {
	if _, err := secretbox.NewKeyRing("a", map[string][]byte{"a": []byte("short")}); err == nil {
		t.Fatal("keys must be 32 bytes")
	}
	if _, err := secretbox.NewKeyRing("missing", map[string][]byte{"a": key(1)}); err == nil {
		t.Fatal("the active key must exist")
	}
}
