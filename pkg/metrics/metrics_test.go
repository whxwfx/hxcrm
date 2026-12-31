package metrics

import (
	"database/sql"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus/testutil"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func TestHandlerRequiresBearer(t *testing.T) {
	m := New()
	h := m.Handler("secret")
	req := httptest.NewRequest(http.MethodGet, "/metrics", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d", rec.Code)
	}
	req.Header.Set("Authorization", "Bearer secret")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
}

func TestGinUsesRouteTemplate(t *testing.T) {
	gin.SetMode(gin.TestMode)
	m := New()
	r := gin.New()
	r.Use(m.Gin())
	r.GET("/users/:id", func(c *gin.Context) { c.Status(http.StatusNoContent) })
	req := httptest.NewRequest(http.MethodGet, "/users/42", nil)
	r.ServeHTTP(httptest.NewRecorder(), req)
	if got := testutil.ToFloat64(m.httpReqs.WithLabelValues("/users/:id", http.MethodGet, "204")); got != 1 {
		t.Fatalf("requests = %v", got)
	}
}

func TestJobAndAuthz(t *testing.T) {
	m := New()
	m.Job("identity.audit-seal", time.Second, nil)
	m.AuthzRebuild(3, 10*time.Millisecond, nil)
	m.Degraded()
	m.RefreshReuse()
	m.AuditEvent("refresh.reuse", "failure")
	m.LoginAttempt("blocked")
	if got := testutil.ToFloat64(m.authzVersion); got != 3 {
		t.Fatalf("version = %v", got)
	}
	if got := testutil.ToFloat64(m.refreshReuse); got != 1 {
		t.Fatalf("reuse = %v", got)
	}
	if got := testutil.ToFloat64(m.auditEvents.WithLabelValues("refresh.reuse", "failure")); got != 1 {
		t.Fatalf("audit = %v", got)
	}
	if got := testutil.ToFloat64(m.loginAttempts.WithLabelValues("blocked")); got != 1 {
		t.Fatalf("login = %v", got)
	}
}

func TestEmptyTokenLeavesMetricsOpenAndRegisterDB(t *testing.T) {
	m := New()
	h := m.Handler("")
	req := httptest.NewRequest(http.MethodGet, "/metrics", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("empty token status = %d", rec.Code)
	}

	db, err := sql.Open("pgx", "postgres://127.0.0.1:1/unused?sslmode=disable")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	m.RegisterDB(nil)
	m.RegisterDB(db)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "go_sql_open_connections") {
		t.Fatalf("db stats missing: %d", rec.Code)
	}
}
