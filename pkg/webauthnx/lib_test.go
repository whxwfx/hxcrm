package webauthnx

import (
	"encoding/json"
	"testing"

	"github.com/google/uuid"

	"github.com/go-webauthn/webauthn/protocol"
	"github.com/go-webauthn/webauthn/webauthn"
)

func TestDiscoverableLoginRequiresUserVerification(t *testing.T) {
	lib, err := NewLib(Config{RPID: "localhost", RPDisplayName: "HXGOAI", Origins: []string{"http://localhost:8000"}})
	if err != nil {
		t.Fatal(err)
	}

	opts, sess, err := lib.BeginDiscoverableLogin()
	if err != nil {
		t.Fatal(err)
	}
	if got := optionUserVerification(t, opts); got != string(protocol.VerificationRequired) {
		t.Fatalf("passkey login userVerification = %q, want required", got)
	}
	var sd webauthn.SessionData
	if err := json.Unmarshal(sess, &sd); err != nil {
		t.Fatal(err)
	}
	if sd.UserVerification != protocol.VerificationRequired {
		t.Fatalf("passkey session userVerification = %q, want required", sd.UserVerification)
	}

	loginOpts, _, err := lib.BeginLogin(User{
		ID: uuid.MustParse("01a28847-54be-70ab-82bb-c668fc112004"), Name: "hxadmin9", DisplayName: "Account",
		Credentials: []Credential{{ID: []byte("0123456789abcdef"), PublicKey: []byte("public-key")}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if got := optionUserVerification(t, loginOpts); got != string(protocol.VerificationPreferred) {
		t.Fatalf("second-factor login userVerification = %q, want preferred", got)
	}
}

func optionUserVerification(t *testing.T, opts []byte) string {
	t.Helper()
	var payload struct {
		PublicKey struct {
			UserVerification string `json:"userVerification"`
		} `json:"publicKey"`
	}
	if err := json.Unmarshal(opts, &payload); err != nil {
		t.Fatal(err)
	}
	return payload.PublicKey.UserVerification
}
