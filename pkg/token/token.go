// Package token issues and verifies access tokens: ES256 JWTs (RFC 9068 profile, typ "at+jwt"). Verification accepts ONLY
// ES256 (no "none", no HMAC: algorithm-confusion safe), requires iss, aud and exp, rejects unknown key ids, and checks the
// token type header. The token carries identity claims only; session state lives on the server.
package token

import (
	"context"
	"crypto/ecdsa"
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"

	"github.com/whxwfx/hxgoai-scaffold/pkg/clock"
)

// Claims lets the caller supply application-specific fields.
type Claims interface {
	jwt.Claims
	SetRegisteredClaims(jwt.RegisteredClaims)
}

var ErrInvalid = errors.New("invalid_token")

type Issuer struct {
	Iss, Aud string
	Signer   func(ctx context.Context) (kid string, key *ecdsa.PrivateKey, err error)
	Clock    clock.Clock
}

// Issue signs the claims, filling the registered claims. It returns the token and its expiry.
func (i Issuer) Issue(ctx context.Context, c Claims, ttl time.Duration) (string, time.Time, error) {
	kid, key, err := i.Signer(ctx)
	if err != nil {
		return "", time.Time{}, err
	}
	now := i.Clock.Now()
	exp := now.Add(ttl)
	subject, err := c.GetSubject()
	if err != nil {
		return "", time.Time{}, err
	}
	c.SetRegisteredClaims(jwt.RegisteredClaims{Issuer: i.Iss, Audience: jwt.ClaimStrings{i.Aud}, Subject: subject,
		IssuedAt: jwt.NewNumericDate(now), NotBefore: jwt.NewNumericDate(now), ExpiresAt: jwt.NewNumericDate(exp), ID: uuid.NewString()})
	t := jwt.NewWithClaims(jwt.SigningMethodES256, c)
	t.Header["kid"] = kid
	t.Header["typ"] = "at+jwt"
	s, err := t.SignedString(key)
	return s, exp, err
}

type Verifier struct {
	Iss, Aud string
	Lookup   func(ctx context.Context, kid string) (*ecdsa.PublicKey, bool)
	Clock    clock.Clock
	Leeway   time.Duration // clock skew tolerance (default 5s)
}

func (v Verifier) VerifyInto(ctx context.Context, raw string, out jwt.Claims) error {
	leeway := v.Leeway
	if leeway == 0 {
		leeway = 5 * time.Second
	}
	parser := jwt.NewParser(jwt.WithValidMethods([]string{"ES256"}), jwt.WithIssuer(v.Iss), jwt.WithAudience(v.Aud),
		jwt.WithExpirationRequired(), jwt.WithLeeway(leeway), jwt.WithTimeFunc(v.Clock.Now))
	tok, err := parser.ParseWithClaims(raw, out, func(t *jwt.Token) (any, error) {
		kid, _ := t.Header["kid"].(string)
		if kid == "" {
			return nil, errors.New("missing kid")
		}
		pk, ok := v.Lookup(ctx, kid)
		if !ok {
			return nil, errors.New("unknown kid")
		}
		return pk, nil
	})
	if err != nil || tok == nil || !tok.Valid {
		return ErrInvalid
	}
	if typ, _ := tok.Header["typ"].(string); typ != "at+jwt" {
		return ErrInvalid
	}
	return nil
}
