package ua_test

import (
	"testing"

	"github.com/whxwfx/hxgoai-scaffold/pkg/ua"
)

func TestParse(t *testing.T) {
	cases := []struct{ raw, os, browser, kind string }{
		{"Mozilla/5.0 (Windows NT 10.0; Win64) AppleWebKit/537.36 Chrome/120.0 Safari/537.36", "Windows", "Chrome", "browser"},
		{"Mozilla/5.0 (Windows NT 10.0) Chrome/120.0 Safari/537.36 Edg/120.0", "Windows", "Edge", "browser"},
		{"Mozilla/5.0 (Macintosh; Intel Mac OS X 14_0) AppleWebKit/605 Version/17 Safari/605", "macOS", "Safari", "browser"},
		{"Mozilla/5.0 (X11; Linux x86_64; rv:121.0) Gecko/20100101 Firefox/121.0", "Linux", "Firefox", "browser"},
		{"Mozilla/5.0 (iPhone; CPU iPhone OS 17_0 like Mac OS X) AppleWebKit Mobile Safari", "iOS", "Safari", "mobile"},
		{"Mozilla/5.0 (Linux; Android 14) Chrome/120 Mobile Safari/537.36", "Android", "Chrome", "mobile"},
		{"", "Unknown", "Unknown", "api"},
	}
	for _, c := range cases {
		o, b, k := ua.Parse(c.raw)
		if o != c.os || b != c.browser || k != c.kind {
			t.Errorf("Parse(%q) = %s/%s/%s, want %s/%s/%s", c.raw, o, b, k, c.os, c.browser, c.kind)
		}
	}
}
