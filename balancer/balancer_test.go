package balancer

import (
	"sync"
	"testing"
)

func newTestBackends(t *testing.T, urls ...string) []*Backend {
	t.Helper()
	backends := make([]*Backend, 0, len(urls))
	for _, u := range urls {
		b, err := NewBackend(u)
		if err != nil {
			t.Fatalf("NewBackend(%q) failed: %v", u, err)
		}
		backends = append(backends, b)
	}
	return backends
}

func TestRoundRobin_CyclesInOrder(t *testing.T) {
	backends := newTestBackends(t, "http://a", "http://b", "http://c")
	rr := NewRoundRobin(backends)

	var got []string
	for i := 0; i < 6; i++ {
		got = append(got, rr.Next().URL.Host)
	}

	want := []string{"a", "b", "c", "a", "b", "c"}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("request %d: got %q, want %q (full sequence: %v)", i, got[i], want[i], got)
		}
	}
}

func TestRoundRobin_SkipsDeadBackends(t *testing.T) {
	backends := newTestBackends(t, "http://a", "http://b", "http://c")
	backends[1].SetAlive(false) // b is down

	rr := NewRoundRobin(backends)
	for i := 0; i < 6; i++ {
		b := rr.Next()
		if b.URL.Host == "b" {
			t.Fatalf("round robin returned a dead backend (b) at request %d", i)
		}
	}
}

func TestRoundRobin_ReturnsNilWhenAllDead(t *testing.T) {
	backends := newTestBackends(t, "http://a", "http://b")
	for _, b := range backends {
		b.SetAlive(false)
	}

	rr := NewRoundRobin(backends)
	if got := rr.Next(); got != nil {
		t.Fatalf("expected nil when all backends are dead, got %v", got.URL)
	}
}

func TestLeastConnections_PicksFewestActiveConns(t *testing.T) {
	backends := newTestBackends(t, "http://a", "http://b", "http://c")
	backends[0].IncrementConns() // a has 1
	backends[0].IncrementConns() // a has 2
	backends[1].IncrementConns() // b has 1
	// c has 0 - should be picked

	lc := NewLeastConnections(backends)
	got := lc.Next()
	if got.URL.Host != "c" {
		t.Fatalf("expected backend c (0 active conns), got %q", got.URL.Host)
	}
}

func TestLeastConnections_SkipsDeadBackends(t *testing.T) {
	backends := newTestBackends(t, "http://a", "http://b")
	backends[0].SetAlive(false)
	lc := NewLeastConnections(backends)
	got := lc.Next()
	if got.URL.Host != "b" {
		t.Fatalf("expected backend b (only alive one), got %q", got.URL.Host)
	}
}

func TestLeastConnections_ConcurrentSafety(t *testing.T) {
	backends := newTestBackends(t, "http://a", "http://b", "http://c")
	lc := NewLeastConnections(backends)

	var wg sync.WaitGroup
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			b := lc.Next()
			if b == nil {
				return
			}
			b.IncrementConns()
			b.IncrementRequests()
			defer b.DecrementConns()
		}()
	}
	wg.Wait()
}
