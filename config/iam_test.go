package config

import "testing"

func TestIAMConfig(t *testing.T) {
	t.Setenv("DATABASE_DSN", samplePostgresDSN)
	t.Setenv("IAM_BASE_URL", "https://iam.internal")
	t.Setenv("IAM_APPLICATION", "crm")
	t.Setenv("IAM_AUDIENCE", "hxcrm-api")
	t.Setenv("IAM_SERVICE_ID", "hxcrm-service")
	t.Setenv("IAM_SERVICE_SECRET", "test-only")
	cfg, err := New("")
	if err != nil || cfg.IAM.ServiceID != "hxcrm-service" || cfg.IAM.ServiceSecret != "test-only" {
		t.Fatalf("IAM config not loaded: %v", err)
	}
	for _, base := range []string{"", "http://iam.internal", "https://me@iam.internal", "https://iam.internal?debug=1"} {
		t.Setenv("IAM_BASE_URL", base)
		if _, err := New(""); err == nil {
			t.Fatalf("invalid IAM address %q", base)
		}
	}
}

func TestIAMApplicationRequired(t *testing.T) {
	t.Setenv("DATABASE_DSN", samplePostgresDSN)
	t.Setenv("IAM_BASE_URL", "https://iam.internal")
	t.Setenv("IAM_SERVICE_ID", "service")
	t.Setenv("IAM_SERVICE_SECRET", "secret")
	t.Setenv("IAM_APPLICATION", "")
	t.Setenv("IAM_AUDIENCE", "")
	if _, err := New(""); err == nil {
		t.Fatal("unbound service accepted")
	}
	t.Setenv("IAM_APPLICATION", "crm")
	t.Setenv("IAM_AUDIENCE", "hxcrm-api")
	t.Setenv("IAM_CLIENT_ID", "c_test")
	t.Setenv("IAM_CLIENT_SECRET", "client-secret")
	t.Setenv("IAM_LOGIN_URL", "https://id.example")
	for _, url := range []string{"", "https://crm.example/", "http://crm.example/api/v1/sso/callback", "https://crm.example/api/v1/sso/callback?next=bad"} {
		t.Setenv("IAM_REDIRECT_URI", url)
		if _, err := New(""); err == nil {
			t.Fatal("invalid callback accepted", url)
		}
	}
	t.Setenv("IAM_REDIRECT_URI", "https://crm.example/api/v1/sso/callback")
	if _, err := New(""); err != nil {
		t.Fatal(err)
	}
}
