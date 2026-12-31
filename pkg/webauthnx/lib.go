package webauthnx

import (
	"bytes"
	"encoding/json"
	"errors"

	"github.com/go-webauthn/webauthn/protocol"
	"github.com/go-webauthn/webauthn/webauthn"
)

// Config is the relying party configuration. RPID must be the effective domain of the origins; Origins are the exact
// origins (scheme://host[:port]) allowed to start ceremonies.
type Config struct {
	RPID          string
	RPDisplayName string
	Origins       []string
}

// Lib implements Engine with github.com/go-webauthn/webauthn (pinned in go.mod; this is the only file that imports it,
// so a library upgrade touches one place). Attestation is not requested (privacy); user verification is "preferred" for
// registration, second-factor login and step-up. Discoverable passkey login requests "required", because that ceremony
// is a passwordless first factor and FinishPasskeyLogin rejects an assertion whose UV flag is false.
type Lib struct{ w *webauthn.WebAuthn }

var _ Engine = (*Lib)(nil)

func NewLib(c Config) (*Lib, error) {
	w, err := webauthn.New(&webauthn.Config{
		RPID: c.RPID, RPDisplayName: c.RPDisplayName, RPOrigins: c.Origins,
		AttestationPreference: protocol.PreferNoAttestation,
		AuthenticatorSelection: protocol.AuthenticatorSelection{
			ResidentKey:      protocol.ResidentKeyRequirementPreferred,
			UserVerification: protocol.VerificationPreferred,
		},
	})
	if err != nil {
		return nil, err
	}
	return &Lib{w: w}, nil
}

type libUser struct{ u User }

func (l libUser) WebAuthnID() []byte          { id := l.u.ID; return id[:] }
func (l libUser) WebAuthnName() string        { return l.u.Name }
func (l libUser) WebAuthnDisplayName() string { return l.u.DisplayName }
func (l libUser) WebAuthnIcon() string        { return "" }
func (l libUser) WebAuthnCredentials() []webauthn.Credential {
	out := make([]webauthn.Credential, 0, len(l.u.Credentials))
	for _, c := range l.u.Credentials {
		tr := make([]protocol.AuthenticatorTransport, 0, len(c.Transports))
		for _, t := range c.Transports {
			tr = append(tr, protocol.AuthenticatorTransport(t))
		}
		out = append(out, webauthn.Credential{
			ID: c.ID, PublicKey: c.PublicKey, AttestationType: c.AttestationType, Transport: tr,
			Flags:         webauthn.CredentialFlags{UserPresent: true, UserVerified: c.UserVerified, BackupEligible: c.BackupEligible, BackupState: c.BackupState},
			Authenticator: webauthn.Authenticator{AAGUID: c.AAGUID, SignCount: c.SignCount},
		})
	}
	return out
}

func fromLib(c *webauthn.Credential) Credential {
	tr := make([]string, 0, len(c.Transport))
	for _, t := range c.Transport {
		tr = append(tr, string(t))
	}
	return Credential{ID: c.ID, PublicKey: c.PublicKey, AAGUID: c.Authenticator.AAGUID, Transports: tr, AttestationType: c.AttestationType,
		SignCount: c.Authenticator.SignCount, UserVerified: c.Flags.UserVerified, BackupEligible: c.Flags.BackupEligible,
		BackupState: c.Flags.BackupState, CloneWarning: c.Authenticator.CloneWarning}
}

func (e *Lib) BeginRegistration(u User, exclude [][]byte) ([]byte, []byte, error) {
	desc := make([]protocol.CredentialDescriptor, 0, len(exclude))
	for _, id := range exclude {
		desc = append(desc, protocol.CredentialDescriptor{Type: protocol.PublicKeyCredentialType, CredentialID: id})
	}
	creation, session, err := e.w.BeginRegistration(libUser{u}, webauthn.WithExclusions(desc))
	if err != nil {
		return nil, nil, err
	}
	return marshal2(creation, session)
}

func marshal2(a, b any) ([]byte, []byte, error) {
	x, err := json.Marshal(a)
	if err != nil {
		return nil, nil, err
	}
	y, err := json.Marshal(b)
	return x, y, err
}

func (e *Lib) FinishRegistration(u User, session, response []byte) (Credential, error) {
	var sd webauthn.SessionData
	if err := json.Unmarshal(session, &sd); err != nil {
		return Credential{}, err
	}
	parsed, err := protocol.ParseCredentialCreationResponseBody(bytes.NewReader(response))
	if err != nil {
		return Credential{}, err
	}
	c, err := e.w.CreateCredential(libUser{u}, sd, parsed)
	if err != nil {
		return Credential{}, err
	}
	return fromLib(c), nil
}

func (e *Lib) BeginLogin(u User) ([]byte, []byte, error) {
	assertion, session, err := e.w.BeginLogin(libUser{u})
	if err != nil {
		return nil, nil, err
	}
	return marshal2(assertion, session)
}

func (e *Lib) FinishLogin(u User, session, response []byte) (Credential, error) {
	var sd webauthn.SessionData
	if err := json.Unmarshal(session, &sd); err != nil {
		return Credential{}, err
	}
	parsed, err := protocol.ParseCredentialRequestResponseBody(bytes.NewReader(response))
	if err != nil {
		return Credential{}, err
	}
	c, err := e.w.ValidateLogin(libUser{u}, sd, parsed)
	if err != nil {
		return Credential{}, err
	}
	return fromLib(c), nil
}

func (e *Lib) BeginDiscoverableLogin() ([]byte, []byte, error) {
	assertion, session, err := e.w.BeginDiscoverableLogin(webauthn.WithUserVerification(protocol.VerificationRequired))
	if err != nil {
		return nil, nil, err
	}
	return marshal2(assertion, session)
}

func (e *Lib) FinishDiscoverableLogin(lookup func(credentialID, userHandle []byte) (User, error), session, response []byte) (User, Credential, error) {
	var sd webauthn.SessionData
	if err := json.Unmarshal(session, &sd); err != nil {
		return User{}, Credential{}, err
	}
	parsed, err := protocol.ParseCredentialRequestResponseBody(bytes.NewReader(response))
	if err != nil {
		return User{}, Credential{}, err
	}
	var found User
	handler := func(rawID, userHandle []byte) (webauthn.User, error) {
		u, err := lookup(rawID, userHandle)
		if err != nil {
			return nil, err
		}
		found = u
		return libUser{u}, nil
	}
	c, err := e.w.ValidateDiscoverableLogin(handler, sd, parsed)
	if err != nil {
		return User{}, Credential{}, err
	}
	if found.ID == ([16]byte{}) {
		return User{}, Credential{}, errors.New("webauthnx: user lookup was not invoked")
	}
	return found, fromLib(c), nil
}
