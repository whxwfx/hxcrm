package logger

import (
	"log/slog"
	"net/http"
	"time"
)

// DoHTTP records an outbound call without exposing URLs, headers, bodies or
// transport errors (which may contain credentials). It does not modify requests.
func DoHTTP(client *http.Client, req *http.Request, operation string) (*http.Response, error) {
	start := time.Now()
	resp, err := client.Do(req)
	status := 0
	if resp != nil {
		status = resp.StatusCode
	}
	level := slog.LevelInfo
	if err != nil || status >= 500 {
		level = slog.LevelError
	} else if status >= 400 {
		level = slog.LevelWarn
	}
	slog.Log(req.Context(), level, "HTTP client request", "operation", operation,
		"method", req.Method, "status", status, "transport_error", err != nil,
		"duration_ms", float64(time.Since(start).Microseconds())/1000)
	return resp, err
}
