package middleware_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/whxwfx/hxgoai-scaffold/internal/controller/restapi/middleware"
	"github.com/whxwfx/hxgoai-scaffold/pkg/i18n"
)

func TestLocalePrefersQueryThenHeader(t *testing.T) {
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	engine.Use(middleware.Locale())
	engine.GET("/lang", func(c *gin.Context) {
		c.String(http.StatusOK, i18n.From(c.Request.Context()))
	})

	call := func(path, header string) string {
		t.Helper()
		req := httptest.NewRequest(http.MethodGet, path, nil)
		if header != "" {
			req.Header.Set("Accept-Language", header)
		}
		rec := httptest.NewRecorder()
		engine.ServeHTTP(rec, req)
		return rec.Body.String()
	}

	if got := call("/lang", ""); got != "zh" {
		t.Fatalf("default: %s", got)
	}
	if got := call("/lang", "en-US"); got != "en" {
		t.Fatalf("header: %s", got)
	}
	if got := call("/lang?lang=en", "zh-CN"); got != "en" {
		t.Fatalf("query wins: %s", got)
	}
}
