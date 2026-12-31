package httpserver

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/whxwfx/hxgoai-scaffold/pkg/logger"
)

func TestRequestIDRejectsMalformedClientValues(t *testing.T) {
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	engine.Use(RequestID)
	engine.GET("/", func(c *gin.Context) { c.Status(http.StatusNoContent) })

	valid := "req-1234.ok_AB"
	cases := []struct {
		name, in, want string
	}{
		{"valid", valid, valid},
		{"too short", "short", ""},
		{"too long", strings.Repeat("a", 65), ""},
		{"illegal char", "bad id!!", ""},
		{"empty", "", ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/", nil)
			if tc.in != "" {
				req.Header.Set("X-Request-ID", tc.in)
			}
			w := httptest.NewRecorder()
			engine.ServeHTTP(w, req)
			got := w.Header().Get("X-Request-ID")
			if !loggerValid(w.Header().Get("X-Trace-ID")) {
				t.Fatalf("trace id = %q", w.Header().Get("X-Trace-ID"))
			}
			if tc.want != "" {
				if got != tc.want {
					t.Fatalf("request id = %q, want %q", got, tc.want)
				}
				return
			}
			if got == "" || got == tc.in || !loggerValid(got) {
				t.Fatalf("malformed %q was reused as %q", tc.in, got)
			}
		})
	}
}

func loggerValid(id string) bool {
	return logger.RequestID(logger.WithRequestID(context.Background(), id)) == id
}
