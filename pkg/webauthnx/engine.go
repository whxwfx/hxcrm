// Package webauthnx isolates the WebAuthn protocol library behind a small interface. The library (go-webauthn) performs the
// protocol and cryptographic verification (challenge, origin, RP ID hash, signature, attestation format); everything else
// — storage, policy, counters, throttling, audit — is implemented in package mfa against this interface, which also lets
// tests run without a physical authenticator (see Fake).
package webauthnx

import "github.com/google/uuid"

// Credential is the library-independent view of a WebAuthn credential.
type Credential struct {
	ID              []byte
	PublicKey       []byte
	AAGUID          []byte
	Transports      []string
	AttestationType string
	SignCount       uint32
	UserVerified    bool
	BackupEligible  bool
	BackupState     bool
	// CloneWarning is set by the protocol library when the signature counter did not advance.
	CloneWarning bool
}

// User is the account as WebAuthn sees it. ID doubles as the opaque user handle (a random UUID: no personal data).
type User struct {
	ID          uuid.UUID
	Name        string
	DisplayName string
	Credentials []Credential
}

// Engine runs the WebAuthn ceremonies. options is the JSON to hand to the browser (navigator.credentials.create/get);
// session is opaque state the caller must keep (single use) until the response arrives; response is the JSON the browser
// returned. Implementations verify challenge, origin and RP ID and return an error on any mismatch.
type Engine interface {
	BeginRegistration(u User, excludeCredentialIDs [][]byte) (options, session []byte, err error)
	FinishRegistration(u User, session, response []byte) (Credential, error)

	BeginLogin(u User) (options, session []byte, err error)
	FinishLogin(u User, session, response []byte) (Credential, error)

	// Discoverable (passkey) login: the user is not known in advance; the authenticator returns a user handle.
	// The ceremony requests user verification so the authenticator must confirm PIN or biometrics.
	BeginDiscoverableLogin() (options, session []byte, err error)
	FinishDiscoverableLogin(lookup func(credentialID, userHandle []byte) (User, error), session, response []byte) (User, Credential, error)
}
