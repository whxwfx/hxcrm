package app

import (
	"bytes"
	"strings"
	"testing"

	"github.com/whxwfx/hxgoai-scaffold/config"
)

func TestReadyBannerStatic(t *testing.T) {
	var out bytes.Buffer
	playReadyBanner(readyBanner{
		Out: &out, Listen: "127.0.0.1:8080", HealthURL: "http://127.0.0.1:8080/healthz",
	})
	got := out.String()
	if strings.Contains(got, "\033") {
		t.Fatalf("static banner used escape codes: %q", got)
	}
	for _, want := range []string{readyLogo[0], "全部组件已就绪，开始服务", "127.0.0.1:8080", "/healthz"} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %q in %q", want, got)
		}
	}
}

func TestReadyBannerAnimated(t *testing.T) {
	var out bytes.Buffer
	playReadyBanner(readyBanner{
		Out: &out, Listen: ":8080", HealthURL: "http://127.0.0.1:8080/healthz",
		MetricsAddr: "127.0.0.1:9090", Animate: true, Color: true,
	})
	got := out.String()
	if !strings.Contains(got, bannerHideCursor) || !strings.Contains(got, bannerShowCursor) {
		t.Fatalf("animated banner missing cursor control: %q", got)
	}
	if !strings.Contains(got, "组件已就绪") || !strings.Contains(got, "127.0.0.1:9090") {
		t.Fatalf("animated banner incomplete: %q", got)
	}
}

func TestReadyEndpoints(t *testing.T) {
	listen, health := readyEndpoints(&config.Config{Server: &config.ServerConfig{Host: "127.0.0.1", Port: 16888}})
	if listen != "127.0.0.1:16888" || health != "http://127.0.0.1:16888/healthz" {
		t.Fatalf("got %s %s", listen, health)
	}
	listen, health = readyEndpoints(&config.Config{Server: &config.ServerConfig{Port: 8080}})
	if listen != ":8080" || health != "http://127.0.0.1:8080/healthz" {
		t.Fatalf("empty host: %s %s", listen, health)
	}
}
