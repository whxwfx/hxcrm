package secret_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"
	"testing"

	"github.com/whxwfx/hxgoai-scaffold/pkg/secret"
)

func TestSecretNeverPrints(t *testing.T) {
	s := secret.Secret("hunter2-hunter2")
	outs := []string{fmt.Sprint(s), fmt.Sprintf("%v %+v %s %#v", s, s, s, s)}
	b, _ := json.Marshal(struct{ P secret.Secret }{s})
	outs = append(outs, string(b))
	var buf bytes.Buffer
	slog.New(slog.NewTextHandler(&buf, nil)).Info("login", "password", s)
	outs = append(outs, buf.String())
	for _, o := range outs {
		if strings.Contains(o, "hunter2") {
			t.Fatalf("secret leaked: %q", o)
		}
	}
	if s.Reveal() != "hunter2-hunter2" {
		t.Fatal("Reveal must return the value")
	}
}
