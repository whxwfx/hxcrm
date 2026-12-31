package httpserver

import (
	"io"
	"net"
	"net/http"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

// 服务器级写超时短于处理时长时，未放开截止时间的响应被截断，放开后完整返回。
func TestWithoutWriteDeadlineSurvivesServerWriteTimeout(t *testing.T) {
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	slow := func(c *gin.Context) {
		time.Sleep(300 * time.Millisecond)
		c.String(http.StatusOK, "complete")
	}
	engine.GET("/cut", slow)
	engine.GET("/kept", WithoutWriteDeadline(), slow)

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	server := &http.Server{
		Handler:      engine,
		ReadTimeout:  time.Second,
		WriteTimeout: 100 * time.Millisecond,
	}
	go server.Serve(listener)
	t.Cleanup(func() { server.Close() })

	body := func(path string) (string, error) {
		resp, err := http.Get("http://" + listener.Addr().String() + path)
		if err != nil {
			return "", err
		}
		defer resp.Body.Close()
		raw, err := io.ReadAll(resp.Body)
		return string(raw), err
	}

	if got, err := body("/cut"); err == nil && got == "complete" {
		t.Fatalf("short write timeout returned the full body %q", got)
	}
	got, err := body("/kept")
	if err != nil {
		t.Fatalf("extended deadline request failed: %v", err)
	}
	if got != "complete" {
		t.Fatalf("extended deadline body = %q, want complete", got)
	}
}
