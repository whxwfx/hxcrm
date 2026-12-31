package webapi

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/whxwfx/hxgoai-scaffold/config"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/spec"
)

func TestPilotChannel(t *testing.T) {
	id := uuid.New()
	for _, tc := range []struct{ mode, want string }{
		{"ok", "sent"}, {"missing", "unknown"}, {"redirect", "unknown"}, {"conflict", "unknown"}, {"failed", "failed"}, {"timeout", "unknown"}, {"receipt", "sent"},
	} {
		t.Run(tc.mode, func(t *testing.T) {
			srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if tc.mode == "timeout" {
					time.Sleep(100 * time.Millisecond)
					return
				}
				if r.Header.Get("Authorization") != "Bearer fixture" || r.Header.Get("Idempotency-Key") != id.String() {
					t.Error("headers")
				}
				if tc.mode == "receipt" {
					if r.Method != "GET" || r.URL.Path != "/deliveries/"+id.String() {
						t.Error("unexpected receipt request")
					}
				} else {
					var req map[string]string
					if r.Method != "POST" || r.URL.Path != "/deliveries" || json.NewDecoder(r.Body).Decode(&req) != nil || req["id"] != id.String() || req["destination"] != "000-1234" || req["account"] != "trial" {
						t.Error("unexpected payload")
					}
				}
				data := map[string]string{"id": id.String(), "state": "sent", "receipt": "R1"}
				switch tc.mode {
				case "redirect":
					http.Redirect(w, r, "/other", 302)
					return
				case "conflict":
					data["id"] = uuid.NewString()
				case "failed":
					data["state"] = "failed"
				case "missing":
					delete(data, "receipt")
				}
				json.NewEncoder(w).Encode(data)
			}))
			defer srv.Close()
			b := NewChannelBridge(&config.Config{Channel: config.ChannelConfig{BaseURL: srv.URL, Account: "trial", APIKey: "fixture", Channels: "phone"}})
			b.client.Transport = srv.Client().Transport
			if tc.mode == "timeout" {
				b.client.Timeout = 20 * time.Millisecond
			}
			var result spec.DeliveryView
			if tc.mode == "receipt" {
				result = b.Lookup(context.Background(), id)
			} else {
				result = b.Send(context.Background(), spec.DeliveryInput{ID: id, Account: "trial", Channel: "phone", Destination: "000-1234"})
			}
			if result.State != tc.want {
				t.Fatal(result)
			}
		})
	}
}
