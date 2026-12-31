package webauthnx

import (
	"encoding/base64"
	"encoding/json"
	"errors"
)

// Fake is a protocol-free Engine for tests: it trusts the JSON it is given (see FakeAttestation / FakeAssertion) and applies
// only the library behaviours the rest of the system relies on (exclusion list, credential must belong to the user,
// CloneWarning when the counter does not advance). It performs NO cryptographic verification and must never be used outside tests.
type Fake struct{}

var _ Engine = Fake{}

func NewFake() Fake { return Fake{} }

type fakeSession struct {
	Kind    string   `json:"kind"`
	User    string   `json:"user,omitempty"`
	Exclude [][]byte `json:"exclude,omitempty"`
}

type fakeResponse struct {
	ID     string `json:"id"`
	PubKey string `json:"pub,omitempty"`
	Count  uint32 `json:"count"`
	UV     bool   `json:"uv"`
	Handle string `json:"handle,omitempty"`
}

func b64(b []byte) string { return base64.StdEncoding.EncodeToString(b) }

// FakeAttestation builds a registration response for FinishRegistration.
func FakeAttestation(credentialID []byte, uv bool) []byte {
	b, _ := json.Marshal(fakeResponse{ID: b64(credentialID), PubKey: b64([]byte("public-key-of-" + string(credentialID))), UV: uv})
	return b
}

// FakeAssertion builds a login response. handle is the user handle (only used by discoverable login).
func FakeAssertion(credentialID []byte, signCount uint32, uv bool, handle []byte) []byte {
	b, _ := json.Marshal(fakeResponse{ID: b64(credentialID), Count: signCount, UV: uv, Handle: b64(handle)})
	return b
}

func session(s fakeSession) []byte { b, _ := json.Marshal(s); return b }

func (Fake) BeginRegistration(u User, exclude [][]byte) ([]byte, []byte, error) {
	return []byte(`{"publicKey":{"fake":"creation"}}`), session(fakeSession{Kind: "reg", User: u.ID.String(), Exclude: exclude}), nil
}

func (Fake) FinishRegistration(u User, sess, response []byte) (Credential, error) {
	var s fakeSession
	var r fakeResponse
	if json.Unmarshal(sess, &s) != nil || json.Unmarshal(response, &r) != nil || s.Kind != "reg" || s.User != u.ID.String() {
		return Credential{}, errors.New("fake: invalid registration")
	}
	id, _ := base64.StdEncoding.DecodeString(r.ID)
	for _, ex := range s.Exclude {
		if string(ex) == string(id) {
			return Credential{}, errors.New("fake: credential excluded")
		}
	}
	pub, _ := base64.StdEncoding.DecodeString(r.PubKey)
	return Credential{ID: id, PublicKey: pub, AAGUID: make([]byte, 16), AttestationType: "none", SignCount: r.Count, UserVerified: r.UV, Transports: []string{"internal"}}, nil
}

func (Fake) BeginLogin(u User) ([]byte, []byte, error) {
	return []byte(`{"publicKey":{"fake":"request"}}`), session(fakeSession{Kind: "login", User: u.ID.String()}), nil
}

func assert(u User, r fakeResponse) (Credential, error) {
	id, _ := base64.StdEncoding.DecodeString(r.ID)
	for _, c := range u.Credentials {
		if string(c.ID) == string(id) {
			out := c
			out.CloneWarning = c.SignCount > 0 && r.Count <= c.SignCount
			out.SignCount = r.Count
			out.UserVerified = r.UV
			return out, nil
		}
	}
	return Credential{}, errors.New("fake: unknown credential")
}

func (Fake) FinishLogin(u User, sess, response []byte) (Credential, error) {
	var s fakeSession
	var r fakeResponse
	if json.Unmarshal(sess, &s) != nil || json.Unmarshal(response, &r) != nil || s.Kind != "login" || s.User != u.ID.String() {
		return Credential{}, errors.New("fake: invalid assertion")
	}
	return assert(u, r)
}

func (Fake) BeginDiscoverableLogin() ([]byte, []byte, error) {
	return []byte(`{"publicKey":{"fake":"discoverable","userVerification":"required"}}`), session(fakeSession{Kind: "disc"}), nil
}

func (Fake) FinishDiscoverableLogin(lookup func(credentialID, userHandle []byte) (User, error), sess, response []byte) (User, Credential, error) {
	var s fakeSession
	var r fakeResponse
	if json.Unmarshal(sess, &s) != nil || json.Unmarshal(response, &r) != nil || s.Kind != "disc" {
		return User{}, Credential{}, errors.New("fake: invalid assertion")
	}
	id, _ := base64.StdEncoding.DecodeString(r.ID)
	handle, _ := base64.StdEncoding.DecodeString(r.Handle)
	u, err := lookup(id, handle)
	if err != nil {
		return User{}, Credential{}, err
	}
	c, err := assert(u, r)
	return u, c, err
}
