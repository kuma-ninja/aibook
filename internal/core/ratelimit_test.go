package core

import (
	"testing"
	"time"
)

// newTestLimiter builds a limiter with a controllable clock and no janitor
// goroutine, so tests are deterministic.
func newTestLimiter(perMinute int, now *time.Time) *RateLimiter {
	return &RateLimiter{
		windows:    make(map[string]*window),
		limit:      perMinute,
		windowSize: time.Minute,
		idleTTL:    10 * time.Minute,
		now:        func() time.Time { return *now },
	}
}

func TestRateLimiter_AllowsUpToLimitThenBlocks(t *testing.T) {
	now := time.Now()
	rl := newTestLimiter(5, &now)

	// First 5 messages in the window are allowed.
	for i := 0; i < 5; i++ {
		if allowed, _ := rl.Allow("k"); !allowed {
			t.Fatalf("message %d should be allowed", i+1)
		}
	}

	// 6th exceeds the limit → blocked, warns once.
	allowed, firstBlock := rl.Allow("k")
	if allowed {
		t.Fatal("6th message should be blocked")
	}
	if !firstBlock {
		t.Fatal("hitting the limit should signal firstBlock=true")
	}

	// 7th still blocked, no repeat warning.
	allowed, firstBlock = rl.Allow("k")
	if allowed || firstBlock {
		t.Fatalf("subsequent block should be allowed=false firstBlock=false, got %v/%v", allowed, firstBlock)
	}
}

func TestRateLimiter_WindowResetsAfterAMinute(t *testing.T) {
	now := time.Now()
	rl := newTestLimiter(3, &now)

	// Use up the allowance and trip the block.
	for i := 0; i < 3; i++ {
		rl.Allow("k")
	}
	if _, firstBlock := rl.Allow("k"); !firstBlock {
		t.Fatal("hitting the limit should warn once")
	}

	// Still inside the same minute: blocked silently, nothing leaks through.
	now = now.Add(59 * time.Second)
	if allowed, firstBlock := rl.Allow("k"); allowed || firstBlock {
		t.Fatalf("inside the window must stay silently blocked, got allowed=%v firstBlock=%v", allowed, firstBlock)
	}

	// After the minute elapses: full allowance resets.
	now = now.Add(2 * time.Second) // 61s past window start
	for i := 0; i < 3; i++ {
		if allowed, _ := rl.Allow("k"); !allowed {
			t.Fatalf("post-reset message %d should be allowed", i+1)
		}
	}
	// Exhausting the fresh window warns again.
	if _, firstBlock := rl.Allow("k"); !firstBlock {
		t.Fatal("a fresh window should warn again")
	}
}

func TestRateLimiter_NoLeakWithinWindow(t *testing.T) {
	now := time.Now()
	rl := newTestLimiter(2, &now)

	rl.Allow("k")
	rl.Allow("k")
	if _, firstBlock := rl.Allow("k"); !firstBlock {
		t.Fatal("expected the limit to trip")
	}

	// Advance second-by-second within the window: never allowed, never re-warned.
	for i := 0; i < 30; i++ {
		now = now.Add(time.Second)
		if allowed, firstBlock := rl.Allow("k"); allowed || firstBlock {
			t.Fatalf("second %d inside window leaked: allowed=%v firstBlock=%v", i+1, allowed, firstBlock)
		}
	}
}

func TestRateLimiter_KeysAreIndependent(t *testing.T) {
	now := time.Now()
	rl := newTestLimiter(1, &now)

	if allowed, _ := rl.Allow("a"); !allowed {
		t.Fatal("first message for a should be allowed")
	}
	if allowed, _ := rl.Allow("a"); allowed {
		t.Fatal("second message for a should be blocked")
	}
	// Different key has its own window.
	if allowed, _ := rl.Allow("b"); !allowed {
		t.Fatal("first message for b should be allowed")
	}
}

func TestRateLimiter_NilIsDisabled(t *testing.T) {
	var rl *RateLimiter // NewRateLimiter(0) returns nil
	allowed, firstBlock := rl.Allow("k")
	if !allowed || firstBlock {
		t.Fatal("nil limiter should allow everything")
	}
}

func TestNewRateLimiter_DisabledWhenNonPositive(t *testing.T) {
	if NewRateLimiter(0) != nil {
		t.Fatal("perMinute=0 should return nil (disabled)")
	}
	if NewRateLimiter(-5) != nil {
		t.Fatal("negative perMinute should return nil (disabled)")
	}
}
