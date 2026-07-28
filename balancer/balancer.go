package balancer

import (
	"net/url"
	"sync"
	"sync/atomic"
)

type Backend struct {
	URL         *url.URL
	alive       atomic.Bool
	activeConns atomic.Int64
	totalReqs   atomic.Int64
	failedReqs  atomic.Int64
}

func NewBackend(rawURL string) (*Backend, error) {
	u, err := url.Parse(rawURL)
	if err != nil {
		return nil, err
	}
	b := &Backend{URL: u}
	b.alive.Store(true)
	return b, nil
}

func (b *Backend) SetAlive(alive bool)   { b.alive.Store(alive) }
func (b *Backend) IsAlive() bool         { return b.alive.Load() }
func (b *Backend) ActiveConns() int64    { return b.activeConns.Load() }
func (b *Backend) IncrementConns()       { b.activeConns.Add(1) }
func (b *Backend) DecrementConns()       { b.activeConns.Add(-1) }
func (b *Backend) IncrementRequests()    { b.totalReqs.Add(1) }
func (b *Backend) IncrementFailures()    { b.failedReqs.Add(1) }
func (b *Backend) TotalRequests() int64  { return b.totalReqs.Load() }
func (b *Backend) FailedRequests() int64 { return b.failedReqs.Load() }

type Balancer interface {
	Next() *Backend
	Backends() []*Backend
	Name() string
}
type roundRobin struct {
	mu       sync.Mutex
	backends []*Backend
	current  int
}

func NewRoundRobin(backends []*Backend) Balancer {
	return &roundRobin{backends: backends, current: -1}
}

func (r *roundRobin) Next() *Backend {
	r.mu.Lock()
	defer r.mu.Unlock()

	n := len(r.backends)
	if n == 0 {
		return nil
	}
	for i := 0; i < n; i++ {
		r.current = (r.current + 1) % n
		b := r.backends[r.current]
		if b.IsAlive() {
			return b
		}
	}
	return nil // no healthy backends
}

func (r *roundRobin) Backends() []*Backend { return r.backends }
func (r *roundRobin) Name() string         { return "round_robin" }

type leastConnections struct {
	mu       sync.Mutex
	backends []*Backend
}

func NewLeastConnections(backends []*Backend) Balancer {
	return &leastConnections{backends: backends}
}

func (l *leastConnections) Next() *Backend {
	l.mu.Lock()
	defer l.mu.Unlock()

	var best *Backend
	var bestConns int64 = -1
	for _, b := range l.backends {
		if !b.IsAlive() {
			continue
		}
		c := b.ActiveConns()
		if bestConns == -1 || c < bestConns {
			best = b
			bestConns = c
		}
	}
	return best
}

func (l *leastConnections) Backends() []*Backend { return l.backends }
func (l *leastConnections) Name() string         { return "least_connections" }
