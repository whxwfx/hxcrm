package app

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"os"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/whxwfx/hxiam/pkg/iamclient"

	"github.com/whxwfx/hxgoai-scaffold/internal/domain/spec"

	"github.com/whxwfx/hxgoai-scaffold/internal/controller/restapi"
	v1 "github.com/whxwfx/hxgoai-scaffold/internal/controller/restapi/v1"
	"github.com/whxwfx/hxgoai-scaffold/internal/controller/restapi/v1/public"
	"github.com/whxwfx/hxgoai-scaffold/internal/repo/webapi"
	"github.com/whxwfx/hxgoai-scaffold/internal/usecase"
)

func TestIAMLiveFixture(t *testing.T) {
	port := os.Getenv("HXCRM_FIXTURE_PORT")
	if port == "" {
		t.Skip("run scripts/test-iam.sh with a local hxiam checkout")
	}
	upstream, _ := url.Parse("http://127.0.0.1:" + port)
	server := httptest.NewTLSServer(httputil.NewSingleHostReverseProxy(upstream))
	defer server.Close()
	const origin = "https://crm.test"
	const callback = origin + "/api/v1/sso/callback"
	api, err := webapi.NewIAM(webapi.IAMOptions{BaseURL: server.URL, ServiceID: os.Getenv("FIXTURE_SERVICE"), ServiceSecret: os.Getenv("FIXTURE_SECRET"), Application: "crm", Audience: "hxcrm-api", TokenIssuer: "https://iam.test", ClientID: os.Getenv("FIXTURE_CLIENT"), ClientSecret: os.Getenv("FIXTURE_CLIENT_SECRET"), RedirectURI: callback, Transport: server.Client().Transport})
	if err != nil {
		t.Fatal(err)
	}
	handler := gin.New()
	restapi.NewRouter(handler, &v1.V1{Access: usecase.NewAccess(api, api), Profile: usecase.NewCurrentProfile(api, api), SSO: &public.SSOAPI{Origin: origin, Sessions: usecase.NewSSO(api, "https://iam.test", os.Getenv("FIXTURE_CLIENT"), callback)}})
	post := func(path, token string, in map[string]string) map[string]any {
		b, _ := json.Marshal(in)
		r, _ := http.NewRequest("POST", server.URL+"/api/v1/"+path, bytes.NewReader(b))
		r.Header.Set("Content-Type", "application/json")
		if token != "" {
			r.Header.Set("Authorization", "Bearer "+token)
		}
		res, err := server.Client().Do(r)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		var out struct {
			Code    int
			Data    map[string]any
			Message string
		}
		if json.NewDecoder(res.Body).Decode(&out) != nil || out.Code != 200 {
			t.Fatalf("IAM %s: %d %d %s", path, res.StatusCode, out.Code, out.Message)
		}
		return out.Data
	}
	cookies := map[string]*http.Cookie{}
	crm := func(method, path string, status int) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, origin+"/api/v1/"+path, nil)
		r.Header.Set("Origin", origin)
		r.Header.Set("X-CRM-Request", "1")
		for _, cookie := range cookies {
			r.AddCookie(cookie)
		}
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, r)
		if rec.Code != status {
			t.Fatalf("CRM %s expected %d, got %d: %s", r.URL.Path, status, rec.Code, rec.Body.String())
		}
		for _, cookie := range rec.Result().Cookies() {
			cookies[cookie.Name] = cookie
		}
		return rec
	}
	login := post("auth/login", "", map[string]string{"identifier": "crmtester", "password": os.Getenv("FIXTURE_PASSWORD"), "client_type": "api"})
	tokens, ok := login["tokens"].(map[string]any)
	if !ok {
		t.Fatal("central login", login["status"])
	}
	token := tokens["access_token"].(string)
	if crmCall(handler, token, "crm/me", "").Code != 401 {
		t.Fatal("central access accepted")
	}
	redirect, _ := crm("GET", "sso/login", 302).Result().Location()
	q := redirect.Query()
	ticket := post("sso/tickets", token, map[string]string{"clientID": q.Get("client_id"), "redirectURI": q.Get("redirect_uri"), "codeChallenge": q.Get("code_challenge")})
	crm("GET", "sso/callback?state="+q.Get("state")+"&ticket="+ticket["ticket"].(string), 303)
	me := crm("GET", "crm/me", 200)
	if !strings.Contains(me.Body.String(), "crm.events#read") || strings.Contains(me.Body.String(), "crm.tasks#manage") {
		t.Fatal("unexpected ops privileges")
	}
	// 原生端使用独立的公开客户端。退出 Web 不应撤销该绑定。
	const loopback = "http://127.0.0.1:43871/callback"
	mobile := os.Getenv("FIXTURE_NATIVE")
	verifier, challenge, err := iamclient.NewVerifier()
	if err != nil {
		t.Fatal(err)
	}
	mobileTicket := post("sso/tickets", token, map[string]string{"clientID": mobile, "redirectURI": loopback, "codeChallenge": challenge})
	native := post("sso/exchange", "", map[string]string{"clientID": mobile, "redirectURI": loopback, "codeVerifier": verifier, "ticket": mobileTicket["ticket"].(string)})
	native = post("sso/refresh", "", map[string]string{"clientID": mobile, "refreshToken": native["refreshToken"].(string)})
	bearer := native["accessToken"].(string)
	session, err := api.GetSession(t.Context(), bearer, spec.ClientMeta{})
	if err != nil || session.ClientID != mobile || !session.Active {
		t.Fatal("native session unavailable", err)
	}
	for _, field := range []string{"name", "phone"} {
		p, err := api.GetPolicy(t.Context(), spec.PolicyQuery{UserID: session.UserID, Object: "crm.directory", Action: "read", Fields: []string{field}})
		if err != nil || p.Allowed != (field == "name") || p.Allowed && (len(p.Scopes) != 1 || p.Scopes[0] != "self") {
			t.Fatal("unexpected directory policy", field, p, err)
		}
	}
	crm("POST", "sso/refresh", 200)
	crm("GET", "crm/me", 200)
	current := cookies["__Host-hxcrm-access"].Value
	crm("POST", "sso/logout", 200)
	if crmCall(handler, current, "crm/me", "").Code != 401 {
		t.Fatal("revocation not applied")
	}

	if crmCall(handler, bearer, "crm/me", "").Code != 200 {
		t.Fatal("web logout revoked native session")
	}
	post("sso/logout", "", map[string]string{"clientID": mobile, "refreshToken": native["refreshToken"].(string), "scope": "central"})
	if crmCall(handler, bearer, "crm/me", "").Code != 401 {
		t.Fatal("central logout did not revoke native session")
	}
}
