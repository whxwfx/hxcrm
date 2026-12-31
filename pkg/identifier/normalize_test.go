package identifier_test

import (
	"bytes"
	"testing"

	"github.com/whxwfx/hxgoai-scaffold/pkg/identifier"
)

func TestNormalizeUsername(t *testing.T) {
	ok := map[string]string{" Alice ": "alice", "ＡＬＩＣＥ": "alice", "bob.smith-1": "bob.smith-1", "u_ser9": "u_ser9"}
	for in, want := range ok {
		got, err := identifier.NormalizeUsername(in)
		if err != nil || got != want {
			t.Errorf("NormalizeUsername(%q) = %q, %v; want %q", in, got, err, want)
		}
	}
	for _, in := range []string{"", "ab", "bad name", "-leading", "名前名前", string(make([]byte, 70))} {
		if _, err := identifier.NormalizeUsername(in); err == nil {
			t.Errorf("NormalizeUsername(%q) should be rejected, got %v", in, err)
		}
	}
}

func TestNormalizeEmail(t *testing.T) {
	got, err := identifier.NormalizeEmail("  Bob@Example.COM ")
	if err != nil || got != "bob@example.com" {
		t.Fatalf("got %q, %v", got, err)
	}
	if got, _ := identifier.NormalizeEmail("a+tag@x.io"); got != "a+tag@x.io" {
		t.Errorf("plus tags must be preserved, got %q", got)
	}
	for _, in := range []string{"", "a@b", "a@@b.com", "<a@b.com>", "Bob <bob@x.com>", "名前@example.com", "a@.com", "a@b.", "no-at-sign.com", "a b@x.com"} {
		if _, err := identifier.NormalizeEmail(in); err == nil {
			t.Errorf("NormalizeEmail(%q) should be rejected, got %v", in, err)
		}
	}
}

func TestNormalizePhone(t *testing.T) {
	for in, want := range map[string]string{"+86 138-0013-8000": "+8613800138000", "+1 (415) 555.0100": "+14155550100", "＋8613800138000": "+8613800138000"} {
		got, err := identifier.NormalizePhone(in)
		if err != nil || got != want {
			t.Errorf("NormalizePhone(%q) = %q, %v; want %q", in, got, err, want)
		}
	}
	for _, in := range []string{"", "13800138000", "+0123456", "+12", "+1234567890123456", "abc"} {
		if _, err := identifier.NormalizePhone(in); err == nil {
			t.Errorf("NormalizePhone(%q) should be rejected, got %v", in, err)
		}
	}
}

func TestHash(t *testing.T) {
	k := []byte("key")
	a := identifier.Hash(k, "email", "a@x.com")
	if len(a) != 32 || !bytes.Equal(a, identifier.Hash(k, "email", "a@x.com")) {
		t.Fatal("hash must be 32 bytes and deterministic")
	}
	if bytes.Equal(a, identifier.Hash([]byte("other"), "email", "a@x.com")) || bytes.Equal(a, identifier.Hash(k, "phone", "a@x.com")) {
		t.Fatal("hash must depend on key and kind")
	}
}
