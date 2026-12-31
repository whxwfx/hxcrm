package request

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

type bindSample struct {
	Code string `json:"code" binding:"required,max=40"`
	Name string `json:"name" binding:"required,max=100"`
}

func TestStrictBody(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for _, tc := range []struct {
		body   string
		status int
	}{
		{"", 400}, {"null", 400}, {"{}", 400}, {`{"code":"ok","name":"x"}{}`, 400}, {`{"name":"x","code":"ok","extra":false}`, 400},
		{`{"name":"` + strings.Repeat("界", 101) + `","code":"ok"}`, 400},
		{`{"name":"a","code":"ok"}` + strings.Repeat(" ", 1<<20), 413},
		{`{"name":"name","code":"ok"}`, 200},
	} {
		rec := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(rec)
		c.Request = httptest.NewRequest(http.MethodPost, "/", strings.NewReader(tc.body))
		c.Request.Body = http.MaxBytesReader(rec, c.Request.Body, 1<<20)
		var v bindSample
		ok := Bind(c, &v)
		if ok != (tc.status == 200) || rec.Code != tc.status || ok && v.Code != "ok" {
			t.Errorf("len=%d: %t %d %#v", len(tc.body), ok, rec.Code, v)
		}
	}
}
