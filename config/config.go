package config

import (
	"encoding/json"
	"fmt"
	"os"
	"time"
)

type Config struct {
	ListenAddr string   `json:"listen_addr"`
	Backends   []string `json:"backends"`

	Algorithm string `json:"algorithm"`

	HealthCheckPath     string `json:"health_check_path"`
	HealthCheckInterval string `json:"health_check_interval"`
	HealthCheckTimeout  string `json:"health_check_timeout"`

	BackendTimeout string `json:"backend_timeout"`
	MaxRetries     int    `json:"max_retries"`

	RateLimitPerSecond float64 `json:"rate_limit_per_second"`
	RateLimitBurst     float64 `json:"rate_limit_burst"`

	EnableGzip bool `json:"enable_gzip"`

	TLS struct {
		Enabled  bool   `json:"enabled"`
		CertFile string `json:"cert_file"`
		KeyFile  string `json:"key_file"`
	} `json:"tls"`
}

func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading config: %w", err)
	}

	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("parsing config: %w", err)
	}

	cfg.applyDefaults()
	return &cfg, cfg.validate()
}

func (c *Config) applyDefaults() {
	if c.ListenAddr == "" {
		c.ListenAddr = ":8080"
	}
	if c.Algorithm == "" {
		c.Algorithm = "round_robin"
	}
	if c.HealthCheckPath == "" {
		c.HealthCheckPath = "/health"
	}
	if c.HealthCheckInterval == "" {
		c.HealthCheckInterval = "5s"
	}
	if c.HealthCheckTimeout == "" {
		c.HealthCheckTimeout = "2s"
	}
	if c.BackendTimeout == "" {
		c.BackendTimeout = "5s"
	}
	if c.RateLimitPerSecond == 0 {
		c.RateLimitPerSecond = 50
	}
	if c.RateLimitBurst == 0 {
		c.RateLimitBurst = 100
	}
}

func (c *Config) validate() error {
	if len(c.Backends) == 0 {
		return fmt.Errorf("config must list at least one backend")
	}
	if c.Algorithm != "round_robin" && c.Algorithm != "least_connections" {
		return fmt.Errorf("algorithm must be 'round_robin' or 'least_connections', got %q", c.Algorithm)
	}
	if c.TLS.Enabled && (c.TLS.CertFile == "" || c.TLS.KeyFile == "") {
		return fmt.Errorf("tls.enabled is true but cert_file/key_file are missing")
	}
	if _, err := c.HealthCheckIntervalDuration(); err != nil {
		return fmt.Errorf("invalid health_check_interval: %w", err)
	}
	if _, err := c.HealthCheckTimeoutDuration(); err != nil {
		return fmt.Errorf("invalid health_check_timeout: %w", err)
	}
	if _, err := c.BackendTimeoutDuration(); err != nil {
		return fmt.Errorf("invalid backend_timeout: %w", err)
	}
	return nil
}

func (c *Config) HealthCheckIntervalDuration() (time.Duration, error) {
	return time.ParseDuration(c.HealthCheckInterval)
}

func (c *Config) HealthCheckTimeoutDuration() (time.Duration, error) {
	return time.ParseDuration(c.HealthCheckTimeout)
}

func (c *Config) BackendTimeoutDuration() (time.Duration, error) {
	return time.ParseDuration(c.BackendTimeout)
}
