package app

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	gormlog "gorm.io/gorm/logger"

	"github.com/whxwfx/hxgoai-scaffold/config"
	"github.com/whxwfx/hxgoai-scaffold/internal/controller/restapi/v1/request"
	"github.com/whxwfx/hxgoai-scaffold/internal/controller/restapi/v1/response"
	"github.com/whxwfx/hxgoai-scaffold/internal/usecase/events"
	"github.com/whxwfx/hxgoai-scaffold/internal/usecase/events/eventbus"
	"github.com/whxwfx/hxgoai-scaffold/pkg/httpserver"
	"github.com/whxwfx/hxgoai-scaffold/pkg/mq"
)

func TestFrameworkFileLogging(t *testing.T) {
	dir := t.TempDir()
	defer gin.SetMode(gin.Mode())
	closeLog, err := startLogging(&config.Config{Logger: &config.LoggerConfig{
		Level: "debug", OutputPaths: []string{filepath.Join(dir, "test.log")},
	}})
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := closeLog(); err != nil {
			t.Error(err)
		}
	}()

	server := httpserver.New(httpserver.WithGinMode(gin.DebugMode))
	server.Engine.GET("/path/:id", func(c *gin.Context) { panic(c.Request.Header.Get("Cookie")) })
	req := httptest.NewRequest(http.MethodGet, "/path/private-id?token=private-token", nil)
	req.Header.Set("Cookie", "session=private-cookie")
	w := httptest.NewRecorder()
	server.Engine.ServeHTTP(w, req)
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d", w.Code)
	}

	panicID := w.Header().Get("X-Request-ID")
	if panicID == "" {
		t.Fatal("no panic request ID")
	}
	queue := mq.NewMemory()
	defer queue.(mq.MQLifecycle).Close()
	bus, err := eventbus.CreateEventBus(nil, queue, zap.S())
	if err != nil {
		t.Fatal(err)
	}
	defer bus.Close()
	handled := make(chan struct{}, 1)
	if err := bus.Subscribe("example", events.HandlerFunc(func(ctx context.Context, _ events.Event) error {
		slog.With("worker", 1).InfoContext(ctx, "event handler")
		handled <- struct{}{}
		return nil
	})); err != nil {
		t.Fatal(err)
	}
	server.Engine.GET("/api/test", func(c *gin.Context) {
		ctx := c.Request.Context()
		if request.Meta(c).RequestID != "request-123" {
			t.Error("audit ID mismatch")
		}
		gormlog.Default.Warn(ctx, "database warning")
		events.Emit(ctx, bus, "example", nil)
		response.Success(c, "ok")
	})
	req = httptest.NewRequest(http.MethodGet, "/api/test", nil)
	req.Header.Set("X-Request-ID", "request-123")
	w = httptest.NewRecorder()
	server.Engine.ServeHTTP(w, req)
	if w.Header().Get("X-Request-ID") != "request-123" || w.Code != 200 {
		t.Fatal(w)
	}
	select {
	case <-handled:
	case <-time.After(2 * time.Second):
		t.Fatal("event not handled")
	}
	if err := bus.Stop(); err != nil {
		t.Fatal(err)
	}

	req = httptest.NewRequest(http.MethodGet, "/private-unknown", nil)
	req.Header.Set("X-Request-ID", "private-invalid!")
	w = httptest.NewRecorder()
	server.Engine.ServeHTTP(w, req)
	missingID := w.Header().Get("X-Request-ID")
	if missingID == "" || missingID == panicID || w.Code != 404 {
		t.Fatal(w)
	}
	files, err := filepath.Glob(filepath.Join(dir, "test-*.log"))
	if err != nil || len(files) != 1 {
		t.Fatalf("log files: %v, %v", files, err)
	}
	b, err := os.ReadFile(files[0])
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"database warning", "GIN-debug", "HTTP handler panic", `"route":"/path/:id"`, `"stack":`} {
		if !bytes.Contains(b, []byte(want)) {
			t.Errorf("missing %s", want)
		}
	}
	wantStatus := map[string]float64{"request-123": 200, panicID: 500, missingID: 404}
	messages := map[string]string{
		"database warning":   "request-123",
		"event handler":      "request-123",
		"event published":    "request-123",
		"event processed":    "request-123",
		"HTTP handler panic": panicID,
	}
	for _, line := range bytes.Split(bytes.TrimSpace(b), []byte("\n")) {
		var row map[string]any
		if err := json.Unmarshal(line, &row); err != nil {
			t.Fatal(err)
		}
		id, _ := row["request_id"].(string)
		msg, _ := row["msg"].(string)
		if msg == "HTTP request" {
			if status, ok := wantStatus[id]; !ok || row["status"] != status || row["duration_ms"] == nil {
				t.Fatalf("bad access record %s", line)
			}
			if id == "request-123" && row["biz_code"] != float64(200) {
				t.Error("missing business code")
			}
			delete(wantStatus, id)
		}
		if want, ok := messages[msg]; ok && id == want {
			delete(messages, msg)
		}
	}
	if len(wantStatus)+len(messages) > 0 {
		t.Fatalf("missing records: %v %v", wantStatus, messages)
	}
	if bytes.Contains(b, []byte("private-")) {
		t.Error("panic log exposed request data")
	}
}
