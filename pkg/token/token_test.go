package token

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"github.com/whxwfx/hxgoai-scaffold/pkg/clock"
)

type testClaims struct {
	jwt.RegisteredClaims
}

func (c *testClaims) SetRegisteredClaims(claims jwt.RegisteredClaims) { c.RegisteredClaims = claims }

func TestIssueAndVerifyAccessToken(t *testing.T) {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 12, 18, 12, 0, 0, 0, time.UTC)
	clk := clock.NewManual(now)
	issuer := Issuer{
		Iss: "https://iam.test", Aud: "hxgoai", Clock: clk,
		Signer: func(context.Context) (string, *ecdsa.PrivateKey, error) { return "k1", key, nil },
	}
	raw, exp, err := issuer.Issue(t.Context(), &testClaims{}, time.Minute)
	if err != nil || raw == "" || !exp.Equal(now.Add(time.Minute)) {
		t.Fatalf("issue: %q %v %v", raw, exp, err)
	}

	verifier := Verifier{
		Iss: "https://iam.test", Aud: "hxgoai", Clock: clk,
		Lookup: func(context.Context, string) (*ecdsa.PublicKey, bool) { return &key.PublicKey, true },
	}
	var got testClaims
	if err := verifier.VerifyInto(t.Context(), raw, &got); err != nil {
		t.Fatal(err)
	}

	clk.Advance(2 * time.Minute)
	if err := verifier.VerifyInto(t.Context(), raw, &testClaims{}); err == nil {
		t.Fatal("expired token accepted")
	}

	other, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	verifier.Clock = clock.NewManual(now)
	verifier.Lookup = func(context.Context, string) (*ecdsa.PublicKey, bool) { return &other.PublicKey, true }
	if err := verifier.VerifyInto(t.Context(), raw, &testClaims{}); err == nil {
		t.Fatal("token verified with the wrong key")
	}
}
