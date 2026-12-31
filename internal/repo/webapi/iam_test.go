package webapi

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/whxwfx/hxgoai-scaffold/internal/domain/ecode"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/spec"
)

type transportFunc func(*http.Request) (*http.Response, error)

func (f transportFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestIAMProtocol(t *testing.T) {
	id, org := uuid.New(), uuid.New()
	var membership = `{"member":true,"permissions":[]}`
	var data string
	client, err := NewIAM(IAMOptions{BaseURL: "https://iam.test/", Application: "crm", ServiceID: "service", ServiceSecret: "secret", Audience: "hxcrm-api", Transport: transportFunc(func(r *http.Request) (*http.Response, error) {
		if r.Method != "POST" || r.Header.Get("Authorization") != "Bearer service.secret" || r.URL.Host != "iam.test" {
			t.Fatal("bad IAM request")
		}
		var input map[string]any
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			t.Fatal(err)
		}
		switch r.URL.Path {
		case "/api/v1/service/sessions/validate":
			if input["accessToken"] != "user-token" || input["audience"] != "hxcrm-api" || input["clientIP"] != "127.0.0.1" {
				t.Fatal("bad session request")
			}
		case "/api/v1/service/authz/policy":
			if input["object"] != "crm.responsibility" || input["action"] != "read" || input["userID"] != id.String() {
				t.Fatal("bad policy request")
			}
		case "/api/v1/service/users/permissions":
			data = membership
		case "/api/v1/service/users/get":
			if input["userID"] != id.String() {
				t.Fatal("bad user request")
			}
		default:
			t.Fatal(r.URL.Path)
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"code":200,"data":` + data + `}`))}, nil
	})})
	if err != nil {
		t.Fatal(err)
	}
	ctx := t.Context()
	data = fmt.Sprintf(`{"active":true,"userID":%q,"sessionID":%q,"sameNetwork":true,"clientID":"c_test","authzVersion":5}`, id, uuid.New())
	session, err := client.GetSession(ctx, "user-token", spec.ClientMeta{IP: "127.0.0.1"})
	if err != nil || !session.Active || !session.SameNetwork || session.UserID != id {
		t.Fatalf("session %v %v", session, err)
	}
	for _, extra := range []string{`"actor":""`, `"clientID":"test","actor":"other"`} {
		data = fmt.Sprintf(`{"active":true,"userID":%q,"sessionID":%q,%s}`, id, uuid.New(), extra)
		v, e := client.GetSession(ctx, "user-token", spec.ClientMeta{IP: "127.0.0.1"})
		if e != nil || v.Active {
			t.Fatal("unexpected central or delegated session")
		}
	}
	q := spec.PolicyQuery{UserID: id, Object: "crm.responsibility", Action: "read", Fields: []string{"ownerID"}}
	for _, effect := range []string{"allow", "mask", "deny"} {
		data = fmt.Sprintf(`{"allowed":true,"scopes":["org"],"orgIDs":[%q],"fields":[{"field":"ownerID","effect":%q}]}`, org, effect)
		p, err := client.GetPolicy(ctx, q)
		if err != nil || p.Allowed != (effect == "allow") || p.Allowed && (len(p.OrgIDs) != 1 || p.OrgIDs[0] != org) {
			t.Fatalf("%s: %+v %v", effect, p, err)
		}
	}
	data = `{"allowed":true,"scopes":["all"],"orgIDs":[],"fields":[]}`
	if _, err := client.GetPolicy(ctx, q); ecode.CodeOf(err) != ecode.ErrCodeIAMUnavailable {
		t.Fatal("incomplete fields accepted")
	}
	data = fmt.Sprintf(`{"active":true,"userID":%q}`, id)
	if ok, err := client.IsActive(ctx, id); !ok || err != nil {
		t.Fatal("active user rejected")
	}
	membership = `{"member":false,"permissions":[]}`
	data = fmt.Sprintf(`{"active":true,"userID":%q}`, id)
	if ok, err := client.IsActive(ctx, id); ok || err != nil {
		t.Fatal("revoked member")
	}
	membership = `{"permissions":[]}`
	data = fmt.Sprintf(`{"active":true,"userID":%q}`, id)
	if _, err := client.IsActive(ctx, id); ecode.CodeOf(err) != ecode.ErrCodeIAMUnavailable {
		t.Fatal("missing membership interpreted as inactive")
	}
	data = `{"active":false}`
	if ok, err := client.IsActive(ctx, id); ok || err != nil {
		t.Fatal("inactive user")
	}
	for _, data = range []string{`{}`, `null`, `{"active":true}`, `{"active":null}`} {
		if _, err := client.IsActive(ctx, id); ecode.CodeOf(err) != ecode.ErrCodeIAMUnavailable {
			t.Fatal("missing status interpreted as inactive")
		}
	}
	if _, err := (&IAM{}).IsActive(ctx, id); ecode.CodeOf(err) != ecode.ErrCodeIAMUnavailable {
		t.Fatal("missing IAM config")
	}
}
