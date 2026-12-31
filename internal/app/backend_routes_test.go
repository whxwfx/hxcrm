package app

import (
	"encoding/json"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/whxwfx/hxgoai-scaffold/docs/swagger"
)

func TestAuditRoutesPostgres(t *testing.T) {
	d := newSalesTest(t)
	engine := d.h.(*gin.Engine)
	d.iam.disabled.Store(true)
	const prefix = "/api/v1/crm/"
	var doc struct {
		Paths map[string]map[string]struct {
			Security  []map[string][]string
			Responses map[string]json.RawMessage
		}
	}
	if err := json.Unmarshal([]byte(swagger.SwaggerInfo.ReadDoc()), &doc); err != nil {
		t.Fatal(err)
	}
	param := regexp.MustCompile(":[A-Za-z0-9_]+")
	n := 0
	for _, r := range engine.Routes() {
		if !strings.HasPrefix(r.Path, prefix) {
			continue
		}
		n++
		path := param.ReplaceAllStringFunc(r.Path, func(s string) string { return "{" + s[1:] + "}" })
		method := strings.ToLower(r.Method)
		op, ok := doc.Paths[path][method]
		if !ok || len(op.Security) != 1 || op.Security[0]["Bearer"] == nil {
			t.Errorf("缺少带 Bearer 的契约 %s %s", r.Method, path)
		}
		for _, status := range []string{"200", "401", "403", "503"} {
			if op.Responses[status] == nil {
				t.Errorf("缺少响应 %s %s %s", r.Method, path, status)
			}
		}
		delete(doc.Paths[path], method)
		url := param.ReplaceAllString(r.Path, uuid.NewString())
		for token, want := range map[string]int{"": 401, "a": 401, "restricted": 403, "degraded": 503} {
			req := httptest.NewRequest(r.Method, url, nil)
			if token != "" {
				req.Header.Set("Authorization", "Bearer "+token)
			}
			rec := httptest.NewRecorder()
			engine.ServeHTTP(rec, req)
			if rec.Code != want || rec.Header().Get("Cache-Control") != "no-store" {
				t.Errorf("%s %s token=%q: %d want %d", r.Method, path, token, rec.Code, want)
			}
		}
	}
	for k, m := range doc.Paths {
		if strings.HasPrefix(k, prefix) && len(m) > 0 {
			t.Errorf("Swagger 未匹配到路由 %s", k)
		}
	}
	if n == 0 {
		t.Fatal("未挂载 CRM 路由")
	}
	t.Logf("verified %d CRM operations", n)
}
