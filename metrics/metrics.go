package metrics

import (
	"fmt"
	"net/http"
	"sort"
	"sync"
	"time"

	"loadbalancer/balancer"
)

type Metrics struct {
	mu            sync.Mutex
	requestsTotal map[string]int64
	latencySumMs  map[string]float64
	latencyCount  map[string]int64
	rateLimited   int64
	startTime     time.Time
	bal           balancer.Balancer
}

func New(bal balancer.Balancer) *Metrics {
	return &Metrics{
		requestsTotal: make(map[string]int64),
		latencySumMs:  make(map[string]float64),
		latencyCount:  make(map[string]int64),
		startTime:     time.Now(),
		bal:           bal,
	}
}

func (m *Metrics) RecordRequest(backend string, statusCode int, duration time.Duration) {
	statusClass := fmt.Sprintf("%dxx", statusCode/100)
	key := backend + "|" + statusClass

	m.mu.Lock()
	defer m.mu.Unlock()
	m.requestsTotal[key]++
	m.latencySumMs[backend] += float64(duration.Microseconds()) / 1000.0
	m.latencyCount[backend]++
}

func (m *Metrics) RecordRateLimited() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.rateLimited++
}

func (m *Metrics) Handler(w http.ResponseWriter, r *http.Request) {
	m.mu.Lock()
	defer m.mu.Unlock()

	w.Header().Set("Content-Type", "text/plain; version=0.0.4")

	fmt.Fprintf(w, "# HELP lb_uptime_seconds Time since the load balancer started\n")
	fmt.Fprintf(w, "# TYPE lb_uptime_seconds gauge\n")
	fmt.Fprintf(w, "lb_uptime_seconds %.0f\n\n", time.Since(m.startTime).Seconds())

	fmt.Fprintf(w, "# HELP lb_requests_total Total proxied requests by backend and status class\n")
	fmt.Fprintf(w, "# TYPE lb_requests_total counter\n")
	keys := make([]string, 0, len(m.requestsTotal))
	for k := range m.requestsTotal {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		backend, class := splitKey(k)
		fmt.Fprintf(w, "lb_requests_total{backend=%q,status=%q} %d\n", backend, class, m.requestsTotal[k])
	}
	fmt.Fprintln(w)

	fmt.Fprintf(w, "# HELP lb_request_latency_ms_avg Average proxied request latency per backend\n")
	fmt.Fprintf(w, "# TYPE lb_request_latency_ms_avg gauge\n")
	for backend, sum := range m.latencySumMs {
		count := m.latencyCount[backend]
		avg := 0.0
		if count > 0 {
			avg = sum / float64(count)
		}
		fmt.Fprintf(w, "lb_request_latency_ms_avg{backend=%q} %.2f\n", backend, avg)
	}
	fmt.Fprintln(w)

	fmt.Fprintf(w, "# HELP lb_rate_limited_total Requests rejected by the rate limiter\n")
	fmt.Fprintf(w, "# TYPE lb_rate_limited_total counter\n")
	fmt.Fprintf(w, "lb_rate_limited_total %d\n\n", m.rateLimited)

	fmt.Fprintf(w, "# HELP lb_backend_healthy Current health status per backend (1=healthy, 0=down)\n")
	fmt.Fprintf(w, "# TYPE lb_backend_healthy gauge\n")
	for _, b := range m.bal.Backends() {
		healthy := 0
		if b.IsAlive() {
			healthy = 1
		}
		fmt.Fprintf(w, "lb_backend_healthy{backend=%q} %d\n", b.URL.String(), healthy)
	}
	fmt.Fprintln(w)

	fmt.Fprintf(w, "# HELP lb_backend_active_connections Current in-flight connections per backend\n")
	fmt.Fprintf(w, "# TYPE lb_backend_active_connections gauge\n")
	for _, b := range m.bal.Backends() {
		fmt.Fprintf(w, "lb_backend_active_connections{backend=%q} %d\n", b.URL.String(), b.ActiveConns())
	}
}

func splitKey(k string) (backend, class string) {
	for i := len(k) - 1; i >= 0; i-- {
		if k[i] == '|' {
			return k[:i], k[i+1:]
		}
	}
	return k, ""
}
