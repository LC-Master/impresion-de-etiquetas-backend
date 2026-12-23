package config

import (
	"strings"
	"testing"
)

func TestLoadRequiresSensitiveEnvVars(t *testing.T) {
	required := []string{
		"SQLSERVER_PASSWORD",
		"SQLSERVER_DATABASE",
		"SQLSERVER_RMH_PASSWORD",
		"SQLSERVER_RMH_DATABASE",
		"JWT_SECRET",
	}
	for _, key := range required {
		t.Setenv(key, "")
	}

	_, err := Load()
	if err == nil {
		t.Fatalf("expected error when required env vars are missing")
	}
	for _, key := range required {
		if !strings.Contains(err.Error(), key) {
			t.Fatalf("expected error to mention %s, got: %v", key, err)
		}
	}
}

func TestLoadSucceedsWithRequiredEnvVarsAndNoHardcodedURLs(t *testing.T) {
	t.Setenv("SQLSERVER_PASSWORD", "test-db-pass")
	t.Setenv("SQLSERVER_DATABASE", "test_db")
	t.Setenv("SQLSERVER_RMH_PASSWORD", "test-rmh-pass")
	t.Setenv("SQLSERVER_RMH_DATABASE", "test_rmh")
	t.Setenv("JWT_SECRET", "test-jwt-secret")
	t.Setenv("CONSULTAN_API_URL", "")
	t.Setenv("WEB_API_URL", "")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("expected Load to succeed, got: %v", err)
	}
	if cfg.ConsultanAPIURL.Host != "" || cfg.WebAPIURL.Host != "" {
		t.Fatalf("expected empty URL defaults, got consultan=%q web=%q", cfg.ConsultanAPIURL.String(), cfg.WebAPIURL.String())
	}
	if cfg.JwtConfig.Secret != "test-jwt-secret" {
		t.Fatalf("unexpected jwt secret: %q", cfg.JwtConfig.Secret)
	}
}
