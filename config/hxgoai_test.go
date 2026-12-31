package config

import (
	"testing"
	"time"
)

func TestAssistantConfig(t *testing.T) {
	t.Setenv("DATABASE_DSN", samplePostgresDSN)
	values := map[string]string{"BASE_URL": "https://model.internal", "API_KEY": "sample", "MODEL": "assistant", "TIMEOUT": "3s", "MICROS_PER_K": "500", "MAX_MICROS": "4500"}
	for k, v := range values {
		t.Setenv("HXGOAI_"+k, v)
	}
	cfg, err := New("")
	if err != nil || cfg.HXGoAI.Timeout != 3*time.Second || cfg.HXGoAI.MaxMicros != 4500 || cfg.HXGoAI.Model != "assistant" {
		t.Fatal(err)
	}
	for key, val := range map[string]string{"BASE_URL": "http://u@internal/api", "MODEL": "", "API_KEY": "bad token", "TIMEOUT": "65s", "MICROS_PER_K": "0", "MAX_MICROS": "-1"} {
		t.Setenv("HXGOAI_"+key, val)
		if _, err := New(""); err == nil {
			t.Fatal(key)
		}
		t.Setenv("HXGOAI_"+key, values[key])
	}
}
