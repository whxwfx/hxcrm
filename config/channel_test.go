package config

import "testing"

func TestPilotConfig(t *testing.T) {
	t.Setenv("DATABASE_DSN", samplePostgresDSN)
	values := map[string]string{"BASE_URL": "https://bridge.internal", "ACCOUNT": "trial", "CHANNELS": "phone,sms", "API_KEY": "synthetic", "RETENTION_DAYS": "10"}
	for k, v := range values {
		t.Setenv("CHANNEL_"+k, v)
	}
	cfg, err := New("")
	if err != nil || cfg.Channel.RetentionDays != 10 || cfg.Channel.Account != "trial" {
		t.Fatal(err)
	}
	for k, v := range map[string]string{"BASE_URL": "http://u@bridge.internal/api", "ACCOUNT": "", "API_KEY": "bad key", "CHANNELS": "fax", "RETENTION_DAYS": "400"} {
		t.Setenv("CHANNEL_"+k, v)
		if _, err := New(""); err == nil {
			t.Fatal(k)
		}
		t.Setenv("CHANNEL_"+k, values[k])
	}
}
