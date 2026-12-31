package httpserver

import (
	"log/slog"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/whxwfx/hxgoai-scaffold/pkg/logger"
)

// RequestID is idempotent so route groups can also run on a standalone engine.
func RequestID(c *gin.Context) {
	ctx := c.Request.Context()
	if logger.RequestID(ctx) == "" {
		ctx = logger.WithRequestID(ctx, c.GetHeader("X-Request-ID"))
		if logger.RequestID(ctx) == "" {
			ctx = logger.WithRequestID(ctx, uuid.NewString())
		}
	}
	if logger.TraceID(ctx) == "" {
		ctx = logger.WithTraceID(ctx, c.GetHeader("X-Trace-ID"))
		if logger.TraceID(ctx) == "" {
			ctx = logger.WithTraceID(ctx, uuid.NewString())
		}
	}
	c.Request = c.Request.WithContext(ctx)
	id := logger.RequestID(ctx)
	c.Set("request_id", id)
	c.Header("X-Request-ID", id)
	c.Header("X-Trace-ID", logger.TraceID(ctx))
	c.Next()
}

// AccessLog runs outside recovery so it observes the final response status.
// Never log raw URLs, headers, payloads or error strings supplied by clients.
func AccessLog(c *gin.Context) {
	start := time.Now()
	c.Next()
	status := c.Writer.Status()
	level := slog.LevelInfo
	switch {
	case status >= 500:
		level = slog.LevelError
	case status >= 400:
		level = slog.LevelWarn
	}
	route := c.FullPath()
	if route == "" {
		route = "<unmatched>"
	}
	attrs := []slog.Attr{
		slog.String("method", c.Request.Method),
		slog.String("route", route),
		slog.String("trace_id", logger.TraceID(c.Request.Context())),
		slog.Int("status", status),
		slog.Float64("duration_ms", float64(time.Since(start).Microseconds())/1000),
		slog.Int("response_bytes", max(0, c.Writer.Size())),
	}
	if code, ok := c.Get("biz_code"); ok {
		attrs = append(attrs, slog.Any("biz_code", code))
	}
	if op := c.GetString("error_op"); op != "" {
		attrs = append(attrs, slog.String("error_op", op))
	}
	slog.LogAttrs(c.Request.Context(), level, "HTTP request", attrs...)
}
