package httpserver

import (
	"io"
	"net"
	"net/http"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

func TestListenReportsOccupiedPortBeforeStarting(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()

	server := New(WithAddress(listener.Addr().String()))
	if err := server.Listen(); err == nil {
		t.Fatal("expected the address conflict during startup")
	}
}

func TestPanicRecoveryAndGracefulShutdown(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := listener.Addr().String()
	listener.Close()

	server := New(WithAddress(addr), WithGinMode(gin.TestMode), WithShutdownTimeout(time.Second))
	server.Engine.GET("/panic", func(c *gin.Context) { panic("boom") })
	server.Engine.GET("/ok", func(c *gin.Context) { c.String(http.StatusOK, "ok") })
	if err := server.Listen(); err != nil {
		t.Fatal(err)
	}
	base := "http://" + addr
	resp, err := http.Get(base + "/panic")
	if err != nil {
		t.Fatal(err)
	}
	io.Copy(io.Discard, resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusInternalServerError {
		t.Fatalf("panic status = %d", resp.StatusCode)
	}
	if resp.Header.Get("X-Request-ID") == "" || resp.Header.Get("X-Trace-ID") == "" {
		t.Fatal("panic response lost request identifiers")
	}
	ok, err := http.Get(base + "/ok")
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(ok.Body)
	ok.Body.Close()
	if ok.StatusCode != http.StatusOK || string(body) != "ok" {
		t.Fatalf("ok = %d %s", ok.StatusCode, body)
	}
	if err := server.Shutdown(); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-server.Notify():
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("shutdown did not finish")
	}
}
