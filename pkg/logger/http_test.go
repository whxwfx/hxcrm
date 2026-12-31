package logger

import (
	"bytes"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"testing"
)

type failedTransport struct{}

func (failedTransport) RoundTrip(*http.Request) (*http.Response, error) {
	return nil, errors.New("private-error")
}

func TestHTTPClientLog(t *testing.T) {
	t.Chdir(t.TempDir())
	closeLog, err := Install(Config{})
	if err != nil {
		t.Fatal(err)
	}
	defer closeLog()
	req, err := http.NewRequestWithContext(WithRequestID(t.Context(), "client-request"), "GET", "https://example.org/private-path?code=private-code", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Authorization", "private-token")
	if _, err := DoHTTP(&http.Client{Transport: failedTransport{}}, req, "test"); err == nil {
		t.Fatal("transport error lost")
	}
	paths, err := filepath.Glob("logs/app-*.log")
	if err != nil || len(paths) != 1 {
		t.Fatal(paths, err)
	}
	data, err := os.ReadFile(paths[0])
	if err != nil || bytes.Contains(data, []byte("private-")) || !bytes.Contains(data, []byte(`"request_id":"client-request"`)) || !bytes.Contains(data, []byte(`"transport_error":true`)) {
		t.Fatal(string(data), err)
	}
}
