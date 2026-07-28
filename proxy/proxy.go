package proxy

import (
	"bytes"
	"io"
	"log/slog"
	"net/http"
	"time"

	"loadbalancer/balancer"
	"loadbalancer/metrics"
)

type Proxy struct {
	bal        balancer.Balancer
	metrics    *metrics.Metrics
	logger     *slog.Logger
	client     *http.Client
	maxRetries int
}

func New(bal balancer.Balancer, m *metrics.Metrics, logger *slog.Logger, backendTimeout time.Duration, maxRetries int) *Proxy {
	return &Proxy{
		bal:     bal,
		metrics: m,
		logger:  logger,
		client: &http.Client{
			Timeout: backendTimeout,
			// Don't follow redirects ourselves - pass them through to the client.
			CheckRedirect: func(req *http.Request, via []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
		maxRetries: maxRetries,
	}
}

func (p *Proxy) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	var bodyBytes []byte
	if r.Body != nil {
		bodyBytes, _ = io.ReadAll(r.Body)
		r.Body.Close()
	}

	tried := make(map[string]bool)
	maxAttempts := p.maxRetries + 1
	var lastErr error

	for attempt := 0; attempt < maxAttempts; attempt++ {
		backend := p.pickUntried(tried)
		if backend == nil {
			break
		}
		tried[backend.URL.String()] = true

		err := p.attempt(backend, w, r, bodyBytes)
		if err == nil {
			return
		}

		lastErr = err
		backend.IncrementFailures()
		p.logger.Warn("backend attempt failed",
			"backend", backend.URL.String(),
			"attempt", attempt+1,
			"error", err,
		)
	}

	p.logger.Error("all backends failed", "path", r.URL.Path, "error", lastErr)
	http.Error(w, "bad gateway: no backend could serve this request", http.StatusBadGateway)
}

func (p *Proxy) pickUntried(tried map[string]bool) *balancer.Backend {
	all := p.bal.Backends()
	for i := 0; i < len(all); i++ {
		b := p.bal.Next()
		if b == nil {
			return nil
		}
		if !tried[b.URL.String()] {
			return b
		}
	}
	return nil
}

func (p *Proxy) attempt(b *balancer.Backend, w http.ResponseWriter, r *http.Request, bodyBytes []byte) error {
	start := time.Now()

	outURL := *r.URL
	outURL.Scheme = b.URL.Scheme
	outURL.Host = b.URL.Host

	var bodyReader io.Reader
	if bodyBytes != nil {
		bodyReader = bytes.NewReader(bodyBytes)
	}

	outReq, err := http.NewRequest(r.Method, outURL.String(), bodyReader)
	if err != nil {
		return err
	}
	outReq.Header = r.Header.Clone()
	outReq.Header.Set("X-Forwarded-For", r.RemoteAddr)
	outReq.Header.Set("X-Forwarded-Host", r.Host)

	b.IncrementConns()
	b.IncrementRequests()
	resp, err := p.client.Do(outReq)
	b.DecrementConns()

	if err != nil {
		return err
	}
	defer resp.Body.Close()

	for k, values := range resp.Header {
		for _, v := range values {
			w.Header().Add(k, v)
		}
	}
	w.WriteHeader(resp.StatusCode)
	io.Copy(w, resp.Body)

	p.metrics.RecordRequest(b.URL.String(), resp.StatusCode, time.Since(start))
	return nil
}
