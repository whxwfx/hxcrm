package webapi

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/whxwfx/hxgoai-scaffold/internal/domain/spec"
)

func TestAssistantHXGoAI(t *testing.T) {
	const good = `{"model":"alias","choices":[{"finish_reason":"stop","message":{"role":"assistant","content":"{\"refs\":[2],\"choice\":\"visit\"}"}}],"usage":{"prompt_tokens":80,"completion_tokens":20,"total_tokens":100}}`
	input := spec.AssistantModelInput{Tool: "profile", Signals: []string{"2 opportunity active demo"}}
	for _, tc := range []struct{ name, raw, want string }{
		{"valid", good, ""},
		{"wrong model", strings.Replace(good, "alias", "other", 1), "invalid_output"},
		{"tool call", strings.Replace(good, `"role"`, `"tool_calls":[{}],"role"`, 1), "invalid_output"},
		{"extra command", strings.Replace(good, `\"choice\"`, `\"url\":\"x\",\"choice\"`, 1), "invalid_output"},
		{"unmetered", strings.Replace(good, "100", "0", 1), "missing_usage"},
		{"overflow", strings.Repeat("x", 65537), "invalid_output"},
		{"timeout", good, "timeout"},
		{"redirect", good, "unavailable"},
		{"budget", strings.NewReplacer("80", "8000", "100", "8020").Replace(good), "budget"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if tc.name == "timeout" {
					time.Sleep(100 * time.Millisecond)
					return
				}
				if tc.name == "redirect" {
					http.Redirect(w, r, "/other", 302)
					return
				}
				b, _ := io.ReadAll(r.Body)
				if r.Method != "POST" || r.URL.Path != "/v1/chat/completions" || r.Header.Get("Authorization") != "Bearer test-key" || strings.Contains(string(b), "test-key") || !strings.Contains(string(b), "2 opportunity active demo") {
					t.Error("unexpected model request")
				}
				io.WriteString(w, tc.raw)
			}))
			defer srv.Close()
			c := NewHXGoAI(srv.URL, "test-key", "alias", time.Second, 250, 1000)
			c.client.Transport = srv.Client().Transport
			if tc.name == "timeout" {
				c.client.Timeout = 20 * time.Millisecond
			}
			out := c.Suggest(context.Background(), input)
			if out.Failure != tc.want || out.Steps != 1 {
				t.Fatal(out)
			}
			if tc.want == "" && (out.CostMicros != 25 || out.Tokens != 100 || out.Choice != "visit" || len(out.Refs) != 1 || out.Refs[0] != 2) {
				t.Fatal(out)
			}
		})
	}
	c := NewHXGoAI("https://example.invalid", "test", "alias", time.Second, 1000, 1)
	if out := c.Suggest(context.Background(), input); out.Failure != "budget" || out.Steps != 0 {
		t.Fatal(out)
	}
}
