package config

import (
	"os"
	"path/filepath"
	"testing"
)

func writeTempConfig(t *testing.T, contents string) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")
	if err := os.WriteFile(path, []byte(contents), 0644); err != nil {
		t.Fatalf("failed to write temp config: %v", err)
	}
	return path
}

func TestLoad_AppliesDefaults(t *testing.T) {
	path := writeTempConfig(t, `{"backends": ["http://localhost:9001"]}`)

	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load returned unexpected error: %v", err)
	}

	if cfg.ListenAddr != ":8080" {
		t.Errorf("expected default listen_addr :8080, got %q", cfg.ListenAddr)
	}
	if cfg.Algorithm != "round_robin" {
		t.Errorf("expected default algorithm round_robin, got %q", cfg.Algorithm)
	}
	if cfg.HealthCheckPath != "/health" {
		t.Errorf("expected default health_check_path /health, got %q", cfg.HealthCheckPath)
	}
	if cfg.RateLimitPerSecond != 50 {
		t.Errorf("expected default rate_limit_per_second 50, got %v", cfg.RateLimitPerSecond)
	}
}

func TestLoad_RejectsEmptyBackends(t *testing.T) {
	path := writeTempConfig(t, `{"backends": []}`)

	if _, err := Load(path); err == nil {
		t.Fatal("expected an error when backends is empty, got nil")
	}
}

func TestLoad_RejectsInvalidAlgorithm(t *testing.T) {
	path := writeTempConfig(t, `{"backends": ["http://localhost:9001"], "algorithm": "random"}`)

	if _, err := Load(path); err == nil {
		t.Fatal("expected an error for an unknown algorithm, got nil")
	}
}

func TestLoad_RejectsTLSWithoutCertAndKey(t *testing.T) {
	path := writeTempConfig(t, `{"backends": ["http://localhost:9001"], "tls": {"enabled": true}}`)

	if _, err := Load(path); err == nil {
		t.Fatal("expected an error when tls.enabled is true but cert/key are missing")
	}
}

func TestLoad_RejectsInvalidDurations(t *testing.T) {
	path := writeTempConfig(t, `{"backends": ["http://localhost:9001"], "backend_timeout": "not-a-duration"}`)

	if _, err := Load(path); err == nil {
		t.Fatal("expected an error for an invalid backend_timeout duration")
	}
}

func TestLoad_MissingFile(t *testing.T) {
	if _, err := Load("/nonexistent/path/config.json"); err == nil {
		t.Fatal("expected an error when the config file doesn't exist")
	}
}
