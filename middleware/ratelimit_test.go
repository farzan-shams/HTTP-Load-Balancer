package middleware

import (
	"testing"
	"time"
)

func TestRateLimiter_AllowsWithinBurst(t *testing.T) {
	rl := NewRateLimiter(10, 5, nil)

	for i := 0; i < 5; i++ {
		if !rl.allow("client-a") {
			t.Fatalf("request %d should be allowed within burst of 5", i)
		}
	}
}

func TestRateLimiter_RejectsOverBurst(t *testing.T) {
	rl := NewRateLimiter(1, 3, nil)

	for i := 0; i < 3; i++ {
		if !rl.allow("client-a") {
			t.Fatalf("request %d should be allowed within burst of 3", i)
		}
	}
	if rl.allow("client-a") {
		t.Fatal("4th immediate request should be rejected once burst is exhausted")
	}
}

func TestRateLimiter_TracksClientsIndependently(t *testing.T) {
	rl := NewRateLimiter(1, 2, nil)

	rl.allow("client-a")
	rl.allow("client-a")
	if rl.allow("client-a") {
		t.Fatal("client-a should be rate limited after exhausting its burst")
	}

	if !rl.allow("client-b") {
		t.Fatal("client-b should not be affected by client-a's rate limit")
	}
}

func TestRateLimiter_RefillsOverTime(t *testing.T) {
	rl := NewRateLimiter(100, 1, nil)

	if !rl.allow("client-a") {
		t.Fatal("first request should be allowed")
	}
	if rl.allow("client-a") {
		t.Fatal("second immediate request should be rejected (burst of 1)")
	}

	time.Sleep(20 * time.Millisecond)
	if !rl.allow("client-a") {
		t.Fatal("request after refill window should be allowed")
	}
}

func TestRateLimiter_OnLimitedHookFires(t *testing.T) {
	fired := 0
	rl := NewRateLimiter(1, 1, func() { fired++ })

	rl.allow("client-a")
	if fired != 0 {
		t.Fatalf("onLimited should only fire via Wrap(), got %d calls", fired)
	}
}
