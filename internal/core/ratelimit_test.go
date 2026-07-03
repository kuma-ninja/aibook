package core

import (
	"testing"
	"time"
)

// newTestLimiter builds a limiter with a controllable clock and no janitor
// goroutine, so tests are deterministic. capacity = burst, refill = perMinute/60.
func newTestLimiter(perMinute, burst int, now *time.Time) *RateLimiter {
	return &RateLimiter{
		buckets:  make(map[string]*tokenBucket),
		capacity: float64(burst),
		refill:   float64(perMinute) / 60.0,
		idleTTL:  10 * time.Minute,
		now:      func() time.Time { return *now },
	}
}

func TestRateLimiter_AllowsUpToCapacityThenBlocks(t *testing.T) {
	now := time.Now()
	rl := newTestLimiter(5, 5, &now)

	// First 5 messages (the burst capacity) are allowed.
	for i := 0; i < 5; i++ {
		allowed, _ := rl.Allow("k")
		if !allowed {
			t.Fatalf("message %d should be allowed", i+1)
		}
	}

	// 6th is blocked, and it's the first block → warn once.
	allowed, firstBlock := rl.Allow("k")
	if allowed {
		t.Fatal("6th message should be blocked")
	}
	if !firstBlock {
		t.Fatal("first block should signal firstBlock=true")
	}

	// 7th is still blocked but no longer the first → no repeat warning.
	allowed, firstBlock = rl.Allow("k")
	if allowed || firstBlock {
		t.Fatalf("subsequent block should be allowed=false firstBlock=false, got %v/%v", allowed, firstBlock)
	}
}

func TestRateLimiter_RefillsOverTime(t *testing.T) {
	now := time.Now()
	rl := newTestLimiter(60, 60, &now) // 1 token/sec

	// Drain the bucket.
	for i := 0; i < 60; i++ {
		if allowed, _ := rl.Allow("k"); !allowed {
			t.Fatalf("drain message %d should be allowed", i+1)
		}
	}
	if allowed, _ := rl.Allow("k"); allowed {
		t.Fatal("bucket should be empty")
	}

	// Advance 2 seconds → ~2 tokens refilled.
	now = now.Add(2 * time.Second)
	if allowed, _ := rl.Allow("k"); !allowed {
		t.Fatal("should be allowed after refill")
	}
	if allowed, _ := rl.Allow("k"); !allowed {
		t.Fatal("second refilled token should be allowed")
	}
	if allowed, _ := rl.Allow("k"); allowed {
		t.Fatal("only ~2 tokens should have refilled")
	}
}

func TestRateLimiter_KeysAreIndependent(t *testing.T) {
	now := time.Now()
	rl := newTestLimiter(1, 1, &now)

	if allowed, _ := rl.Allow("a"); !allowed {
		t.Fatal("first message for a should be allowed")
	}
	if allowed, _ := rl.Allow("a"); allowed {
		t.Fatal("second message for a should be blocked")
	}
	// Different key has its own bucket.
	if allowed, _ := rl.Allow("b"); !allowed {
		t.Fatal("first message for b should be allowed")
	}
}

func TestRateLimiter_WarnResetsAfterRecovery(t *testing.T) {
	now := time.Now()
	rl := newTestLimiter(60, 60, &now)

	// Drain and trigger the first block.
	for i := 0; i < 60; i++ {
		rl.Allow("k")
	}
	if _, firstBlock := rl.Allow("k"); !firstBlock {
		t.Fatal("expected first block warning")
	}

	// Recover fully, consume, drain again → a NEW streak should warn again.
	now = now.Add(2 * time.Minute)
	for i := 0; i < 60; i++ {
		rl.Allow("k")
	}
	if _, firstBlock := rl.Allow("k"); !firstBlock {
		t.Fatal("a fresh block streak should warn again")
	}
}

func TestRateLimiter_NilIsDisabled(t *testing.T) {
	var rl *RateLimiter // NewRateLimiter(0, 5) returns nil
	allowed, firstBlock := rl.Allow("k")
	if !allowed || firstBlock {
		t.Fatal("nil limiter should allow everything")
	}
}

func TestNewRateLimiter_DisabledWhenNonPositive(t *testing.T) {
	if NewRateLimiter(0, 5) != nil {
		t.Fatal("perMinute=0 should return nil (disabled)")
	}
	if NewRateLimiter(-5, 5) != nil {
		t.Fatal("negative perMinute should return nil (disabled)")
	}
}

func TestNewRateLimiter_BurstDecoupledFromRate(t *testing.T) {
	// High sustained rate, tiny burst: the burst caps back-to-back sends.
	rl := NewRateLimiter(120, 3)
	if rl.capacity != 3 {
		t.Fatalf("capacity should equal burst (3), got %v", rl.capacity)
	}
	if rl.refill != 2.0 { // 120/60
		t.Fatalf("refill should be perMinute/60 (2.0), got %v", rl.refill)
	}
	// Only `burst` messages allowed instantly, regardless of the high rate.
	for i := 0; i < 3; i++ {
		if allowed, _ := rl.Allow("k"); !allowed {
			t.Fatalf("burst message %d should be allowed", i+1)
		}
	}
	if allowed, firstBlock := rl.Allow("k"); allowed || !firstBlock {
		t.Fatalf("4th instant message should be blocked+warned, got allowed=%v firstBlock=%v", allowed, firstBlock)
	}
}

func TestNewRateLimiter_ZeroBurstFallsBackToRate(t *testing.T) {
	rl := NewRateLimiter(10, 0)
	if rl.capacity != 10 {
		t.Fatalf("burst<=0 should fall back to perMinute (10), got %v", rl.capacity)
	}
}
