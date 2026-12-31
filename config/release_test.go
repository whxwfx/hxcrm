package config

import "testing"

func TestReleaseRejectsExampleDSN(t *testing.T) {
	cfg := emptyConfig()
	cfg.Server.Mode = "release"
	cfg.Database.DSN = "postgres://hxgoai:CHANGE_ME@127.0.0.1:5432/scaffold?sslmode=disable"
	if err := Validate(cfg); err == nil {
		t.Fatal("expected example credentials to fail in release")
	}
}

func TestDebugAllowsExampleDSN(t *testing.T) {
	cfg := emptyConfig()
	cfg.Server.Mode = "debug"
	cfg.Database.DSN = "postgres://hxgoai:CHANGE_ME@127.0.0.1:5432/scaffold?sslmode=disable"
	if err := Validate(cfg); err != nil {
		t.Fatal(err)
	}
}
