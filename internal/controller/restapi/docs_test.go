package restapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestMountDocsToggle(t *testing.T) {
	defer gin.SetMode(gin.Mode())
	gin.SetMode(gin.TestMode)

	off := gin.New()
	MountDocs(off, false)
	rec := httptest.NewRecorder()
	off.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/swagger/index.html", nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("disabled docs status = %d", rec.Code)
	}

	on := gin.New()
	MountDocs(on, true)
	page := httptest.NewRecorder()
	on.ServeHTTP(page, httptest.NewRequest(http.MethodGet, "/swagger/index.html", nil))
	if page.Code != http.StatusOK || !strings.Contains(page.Body.String(), "swagger") {
		t.Fatalf("docs page: %d %s", page.Code, page.Body.String())
	}

	spec := httptest.NewRecorder()
	on.ServeHTTP(spec, httptest.NewRequest(http.MethodGet, "/swagger/doc.json", nil))
	if spec.Code != http.StatusOK {
		t.Fatalf("doc.json status = %d", spec.Code)
	}
	var doc struct {
		Host  string         `json:"host"`
		Info  map[string]any `json:"info"`
		Paths map[string]any `json:"paths"`
	}
	if err := json.Unmarshal(spec.Body.Bytes(), &doc); err != nil {
		t.Fatal(err)
	}
	if doc.Info["title"] != "HXCRM API" {
		t.Fatalf("title = %v", doc.Info["title"])
	}
	if doc.Host != "" {
		t.Fatalf("built-in docs host = %q, want empty so Try it out uses the current server", doc.Host)
	}
	if len(doc.Paths) == 0 {
		t.Fatal("doc.json has no paths")
	}

	redirect := httptest.NewRecorder()
	on.ServeHTTP(redirect, httptest.NewRequest(http.MethodGet, "/swagger", nil))
	if redirect.Code != http.StatusFound || redirect.Header().Get("Location") != "/swagger/index.html" {
		t.Fatalf("redirect = %d %s", redirect.Code, redirect.Header().Get("Location"))
	}
}
