package i18n

import (
	"context"
	"testing"
)

func TestMatch(t *testing.T) {
	if got := Match("en-US,en;q=0.9,zh;q=0.8"); got != "en" {
		t.Fatalf("en-US = %s", got)
	}
	if got := Match("zh-CN"); got != "zh" {
		t.Fatalf("zh-CN = %s", got)
	}
	if got := Match("fr"); got != "en" {
		t.Fatalf("fr = %s", got)
	}
	if got := Match(""); got != DefaultLang {
		t.Fatalf("empty = %s", got)
	}
}

func TestFrom(t *testing.T) {
	var missing context.Context
	if From(missing) != DefaultLang || From(context.Background()) != DefaultLang {
		t.Fatal("missing language should fall back")
	}
	ctx := With(context.Background(), "en")
	if From(ctx) != "en" {
		t.Fatal(From(ctx))
	}
}
