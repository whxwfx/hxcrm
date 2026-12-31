package public

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/whxwfx/hxgoai-scaffold/internal/domain/spec"
	"github.com/whxwfx/hxgoai-scaffold/internal/usecase"
)

type appSessions struct {
	t                *testing.T
	challenge, scope string
	exchanges        int
}

func (s *appSessions) Exchange(_ context.Context, ticket, verifier string) (spec.AppTokensView, error) {
	s.exchanges++
	h := sha256.Sum256([]byte(verifier))
	if ticket != "ticket" || base64.RawURLEncoding.EncodeToString(h[:]) != s.challenge {
		s.t.Fatal("incorrect ticket or verifier")
	}
	return spec.AppTokensView{AccessToken: "private-access", RefreshToken: "private-refresh", ExpiresAt: time.Now().Add(time.Minute)}, nil
}

func (s *appSessions) Refresh(_ context.Context, refresh string) (spec.AppTokensView, error) {
	if refresh != "private-refresh" {
		s.t.Fatal("wrong refresh cookie")
	}
	return spec.AppTokensView{AccessToken: "next-access", RefreshToken: "next-refresh", ExpiresAt: time.Now().Add(time.Minute)}, nil
}

func (s *appSessions) Logout(_ context.Context, refresh, scope string) error {
	if refresh != "next-refresh" {
		s.t.Fatal("refresh cookie not rotated")
	}
	s.scope = scope
	return nil
}

func TestBrowserSession(t *testing.T) {
	const origin = "https://crm.example"
	const redirect = origin + "/api/v1/sso/callback"
	repo := &appSessions{t: t}
	a := &SSOAPI{Origin: origin, Sessions: usecase.NewSSO(repo, "https://iam.example", "c_01", redirect)}
	engine := gin.New()
	g := engine.Group("/api/v1")
	a.Mount(g)
	g.POST("/write", func(c *gin.Context) {
		if c.GetHeader("Authorization") != "Bearer private-access" {
			c.Status(401)
			return
		}
		c.Status(204)
	})
	cookies := map[string]*http.Cookie{}
	call := func(path, source, header string, status int) *httptest.ResponseRecorder {
		t.Helper()
		method := "POST"
		if strings.HasPrefix(path, "sso/login") || strings.HasPrefix(path, "sso/callback") {
			method = "GET"
		}
		req := httptest.NewRequest(method, origin+"/api/v1/"+path, nil)
		for _, v := range cookies {
			req.AddCookie(v)
		}
		req.Header.Set("Origin", source)
		req.Header.Set("X-CRM-Request", header)
		w := httptest.NewRecorder()
		engine.ServeHTTP(w, req)
		if w.Code != status || strings.Contains(w.Body.String(), "private-") {
			t.Fatalf("%s: %d want %d", path, w.Code, status)
		}
		if method == "GET" && w.Header().Get("Cache-Control") != "no-store" {
			t.Fatal("cacheable login")
		}
		for _, v := range w.Result().Cookies() {
			if !v.Secure || !v.HttpOnly || v.SameSite != http.SameSiteLaxMode || v.Path != "/" || v.Domain != "" {
				t.Fatal("unsafe cookie")
			}
			if v.MaxAge < 0 {
				delete(cookies, v.Name)
			} else {
				cookies[v.Name] = v
			}
		}
		return w
	}
	call("sso/login", "", "", 302)
	call("sso/callback?ticket=ticket&state=wrong", "", "", 401)
	if repo.exchanges != 0 || len(cookies) != 0 {
		t.Fatal("bad state consumed ticket")
	}
	loc, err := call("sso/login", "", "", 302).Result().Location()
	if err != nil || loc.Host != "iam.example" || loc.Path != "/user/sso" || loc.Query().Get("redirect_uri") != redirect || loc.Query().Get("client_id") != "c_01" {
		t.Fatal("invalid SSO URL")
	}
	repo.challenge = loc.Query().Get("code_challenge")
	callback := "sso/callback?ticket=ticket&state=" + loc.Query().Get("state")
	call(callback, "", "", 303)
	call(callback, "", "", 401)
	if repo.exchanges != 1 {
		t.Fatal("callback reused")
	}
	for _, path := range []string{"write", "sso/refresh", "sso/logout"} {
		call(path, origin, "", 403)
		call(path, "https://other.example", "1", 403)
	}
	call("write", origin, "1", 204)
	call("sso/refresh", origin, "1", 200)
	call("sso/logout?scope=unknown", origin, "1", 400)
	call("sso/logout?scope=application", origin, "1", 200)
	if repo.scope != "application" || len(cookies) != 0 {
		t.Fatal("logout did not clear session")
	}
}
