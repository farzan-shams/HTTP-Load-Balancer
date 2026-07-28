package health

import (
	"log/slog"
	"net/http"
	"time"

	"loadbalancer/balancer"
)

type Checker struct {
	backends []*balancer.Backend
	path     string
	interval time.Duration
	timeout  time.Duration
	client   *http.Client
	logger   *slog.Logger
}

func NewChecker(backends []*balancer.Backend, path string, interval, timeout time.Duration, logger *slog.Logger) *Checker {
	return &Checker{
		backends: backends,
		path:     path,
		interval: interval,
		timeout:  timeout,
		client:   &http.Client{Timeout: timeout},
		logger:   logger,
	}
}

func (c *Checker) Run() {
	c.checkAll()

	ticker := time.NewTicker(c.interval)
	defer ticker.Stop()
	for range ticker.C {
		c.checkAll()
	}
}

func (c *Checker) checkAll() {
	for _, b := range c.backends {
		go c.checkOne(b)
	}
}

func (c *Checker) checkOne(b *balancer.Backend) {
	url := b.URL.String() + c.path
	resp, err := c.client.Get(url)

	wasAlive := b.IsAlive()
	nowAlive := err == nil && resp.StatusCode >= 200 && resp.StatusCode < 300
	if resp != nil {
		resp.Body.Close()
	}

	b.SetAlive(nowAlive)

	if wasAlive != nowAlive {
		if nowAlive {
			c.logger.Info("backend recovered", "backend", b.URL.String())
		} else {
			reason := "unhealthy status"
			if err != nil {
				reason = err.Error()
			}
			c.logger.Warn("backend marked down", "backend", b.URL.String(), "reason", reason)
		}
	}
}
