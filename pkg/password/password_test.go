package password_test

import (
	"context"
	"strings"
	"testing"

	"github.com/whxwfx/hxgoai-scaffold/pkg/password"
	"github.com/whxwfx/hxgoai-scaffold/pkg/secret"
)

var fast = password.Params{Memory: 8 * 1024, Time: 1, Threads: 1, SaltLen: 16, KeyLen: 32}

func newHasher(t *testing.T, p password.Params, pepper []byte) *password.Argon2id {
	t.Helper()
	h, err := password.NewArgon2id(p, pepper, 4)
	if err != nil {
		t.Fatal(err)
	}
	return h
}

func TestHashVerifyRoundTrip(t *testing.T) {
	ctx := context.Background()
	h := newHasher(t, fast, nil)
	enc, err := h.Hash(ctx, "correct horse battery")
	if err != nil || !strings.HasPrefix(enc, "$argon2id$v=19$m=8192,t=1,p=1$") {
		t.Fatalf("unexpected hash %q, %v", enc, err)
	}
	if ok, needs, err := h.Verify(ctx, enc, "correct horse battery"); err != nil || !ok || needs {
		t.Fatalf("verify: ok=%v needs=%v err=%v", ok, needs, err)
	}
	if ok, _, _ := h.Verify(ctx, enc, "wrong"); ok {
		t.Fatal("wrong password must not verify")
	}
	enc2, _ := h.Hash(ctx, "correct horse battery")
	if enc == enc2 {
		t.Fatal("salts must differ between hashes")
	}
}

func TestNeedsRehashWhenParamsChange(t *testing.T) {
	ctx := context.Background()
	old := newHasher(t, fast, nil)
	stronger := fast
	stronger.Memory = 16 * 1024
	cur := newHasher(t, stronger, nil)
	enc, _ := old.Hash(ctx, "pw-pw-pw-pw-pw")
	ok, needs, err := cur.Verify(ctx, enc, "pw-pw-pw-pw-pw")
	if err != nil || !ok || !needs {
		t.Fatalf("ok=%v needs=%v err=%v; want a valid hash flagged for upgrade", ok, needs, err)
	}
}

func TestPepperIsRequiredToVerify(t *testing.T) {
	ctx := context.Background()
	withPepper := newHasher(t, fast, []byte("pepper"))
	without := newHasher(t, fast, nil)
	enc, _ := withPepper.Hash(ctx, "pw-pw-pw-pw-pw")
	if ok, _, _ := without.Verify(ctx, enc, "pw-pw-pw-pw-pw"); ok {
		t.Fatal("hash made with a pepper must not verify without it")
	}
	if ok, _, _ := withPepper.Verify(ctx, enc, "pw-pw-pw-pw-pw"); !ok {
		t.Fatal("hash must verify with the pepper")
	}
}

func TestMalformedAndHostileHashes(t *testing.T) {
	ctx := context.Background()
	h := newHasher(t, fast, nil)
	for _, enc := range []string{"", "plaintext", "$argon2i$v=19$m=8192,t=1,p=1$c2FsdHNhbHRzYWx0$aGFzaGhhc2hoYXNoaGFzaA",
		"$argon2id$v=19$m=999999999,t=1,p=1$c2FsdHNhbHRzYWx0$aGFzaGhhc2hoYXNoaGFzaA", "$argon2id$v=19$m=8192,t=1,p=1$!!$!!"} {
		if ok, _, err := h.Verify(ctx, enc, "x"); ok || err == nil {
			t.Errorf("Verify(%q) must fail with an error, got ok=%v err=%v", enc, ok, err)
		}
	}
	h.DummyVerify(ctx, "anything") // must not panic
}

func TestWeakParamsRejected(t *testing.T) {
	if _, err := password.NewArgon2id(password.Params{Memory: 1024, Time: 1, Threads: 1, SaltLen: 16, KeyLen: 32}, nil, 1); err == nil {
		t.Fatal("tiny memory cost must be rejected")
	}
}

func TestPolicy(t *testing.T) {
	p := password.DefaultPolicy()
	cases := []struct {
		pw    secret.Secret
		hints []string
		want  string // "" = accepted
	}{
		{"correct horse battery", nil, ""},
		{"short", nil, "weak_password:too_short"},
		{"password1234", nil, "weak_password:too_common"},
		{"qwerty123456", nil, "weak_password:too_common"},
		{"aaaaaaaaaaaaaaaa", nil, "weak_password:repetitive"},
		{secret.Secret(strings.Repeat("x1", 80)), nil, "weak_password:too_long"},
		{"my-alice-secret-phrase", []string{"Alice"}, "weak_password:contains_identifier"},
		{"my-alice-secret-phrase", []string{"al"}, ""},    // hints shorter than 3 chars are ignored
		{"ｐａｓｓｗｏｒｄ１２３４", nil, "weak_password:too_common"}, // NFKC folds full-width forms
	}
	for _, c := range cases {
		err := p.Check(c.pw, c.hints...)
		switch {
		case c.want == "" && err != nil:
			t.Errorf("Check(%q) unexpectedly rejected: %v", "…", err)
		case c.want != "" && (err == nil || !strings.Contains(err.Error(), c.want)):
			t.Errorf("Check should fail with %s, got %v", c.want, err)
		}
	}
}
