package main

import (
	"flag"
	"log/slog"
	"net/http"
	"os"

	"loadbalancer/balancer"
	"loadbalancer/config"
	"loadbalancer/health"
	"loadbalancer/metrics"
	"loadbalancer/middleware"
	"loadbalancer/proxy"
)

func main() {
	configPath := flag.String("config", "config.json", "path to JSON config file")
	flag.Parse()

	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	cfg, err := config.Load(*configPath)
	if err != nil {
		logger.Error("failed to load config", "error", err)
		os.Exit(1)
	}

	backends := make([]*balancer.Backend, 0, len(cfg.Backends))
	for _, raw := range cfg.Backends {
		b, err := balancer.NewBackend(raw)
		if err != nil {
			logger.Error("invalid backend URL", "url", raw, "error", err)
			os.Exit(1)
		}
		backends = append(backends, b)
	}

	var bal balancer.Balancer
	switch cfg.Algorithm {
	case "least_connections":
		bal = balancer.NewLeastConnections(backends)
	default:
		bal = balancer.NewRoundRobin(backends)
	}
	logger.Info("load balancer starting",
		"algorithm", bal.Name(),
		"backends", cfg.Backends,
		"listen_addr", cfg.ListenAddr,
	)

	healthInterval, _ := cfg.HealthCheckIntervalDuration()
	healthTimeout, _ := cfg.HealthCheckTimeoutDuration()
	checker := health.NewChecker(backends, cfg.HealthCheckPath, healthInterval, healthTimeout, logger)
	go checker.Run()

	m := metrics.New(bal)
	backendTimeout, _ := cfg.BackendTimeoutDuration()
	p := proxy.New(bal, m, logger, backendTimeout, cfg.MaxRetries)

	rateLimiter := middleware.NewRateLimiter(cfg.RateLimitPerSecond, cfg.RateLimitBurst, m.RecordRateLimited)

	var proxyHandler http.Handler = p
	proxyHandler = rateLimiter.Wrap(proxyHandler)
	if cfg.EnableGzip {
		proxyHandler = middleware.Gzip(proxyHandler)
	}
	proxyHandler = middleware.Logging(logger)(proxyHandler)

	mux := http.NewServeMux()
	mux.Handle("/metrics", http.HandlerFunc(m.Handler))
	mux.Handle("/", proxyHandler)

	server := &http.Server{
		Addr:    cfg.ListenAddr,
		Handler: mux,
	}

	if cfg.TLS.Enabled {
		logger.Info("listening with TLS", "addr", cfg.ListenAddr)
		err = server.ListenAndServeTLS(cfg.TLS.CertFile, cfg.TLS.KeyFile)
	} else {
		logger.Info("listening", "addr", cfg.ListenAddr)
		err = server.ListenAndServe()
	}
	if err != nil && err != http.ErrServerClosed {
		logger.Error("server stopped", "error", err)
		os.Exit(1)
	}
}
