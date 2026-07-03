package core

import (
	"sync"
	"time"
)

// RateLimiter is an in-memory, per-key fixed-window rate limiter: each key may
// send up to `limit` messages per one-minute window. Once the limit is hit,
// every further message in that window is dropped — no reply, no AI call — until
// the window rolls over and the full allowance resets. This throttles abusive
// senders before they reach the paid Foundry calls or the DB.
//
// Process-local: with a single Container App replica that's the whole blast
// radius. Scaled horizontally, each replica keeps its own counters (effective
// limit = limit × replicas) — fine for basic spam/DoS defense; use a shared
// store (Redis) if a strict global limit ever matters.
type RateLimiter struct {
	mu         sync.Mutex
	windows    map[string]*window
	limit      int
	windowSize time.Duration // fixed at one minute
	idleTTL    time.Duration // keys untouched for longer than this are pruned
	now        func() time.Time
}

type window struct {
	start  time.Time
	count  int
	warned bool // whether the one-time "slow down" notice was sent this window
}

// NewRateLimiter builds a limiter allowing perMinute messages per rolling minute
// per key. A background janitor prunes idle keys so memory can't grow without
// bound. perMinute <= 0 returns nil, meaning "disabled" — callers must nil-check.
func NewRateLimiter(perMinute int) *RateLimiter {
	if perMinute <= 0 {
		return nil
	}
	rl := &RateLimiter{
		windows:    make(map[string]*window),
		limit:      perMinute,
		windowSize: time.Minute,
		idleTTL:    10 * time.Minute,
		now:        time.Now,
	}
	go rl.janitor()
	return rl
}

// Allow records one message for key and reports whether it's within the limit.
// When blocked, firstBlock is true exactly once per window so the caller can send
// a single "slow down" notice; every later message in the same window returns
// firstBlock=false and is dropped silently (no reply, no AI call).
func (rl *RateLimiter) Allow(key string) (allowed bool, firstBlock bool) {
	if rl == nil {
		return true, false
	}

	rl.mu.Lock()
	defer rl.mu.Unlock()

	now := rl.now()
	w, ok := rl.windows[key]
	if !ok || now.Sub(w.start) >= rl.windowSize {
		// New key, or the previous window has fully elapsed → fresh allowance.
		rl.windows[key] = &window{start: now, count: 1}
		return true, false
	}

	if w.count < rl.limit {
		w.count++
		return true, false
	}

	// Limit reached for this window: block. Warn exactly once.
	if !w.warned {
		w.warned = true
		return false, true
	}
	return false, false
}

// janitor periodically drops windows whose start is older than idleTTL. Active
// keys reset their window (and thus start) at least once a minute, so they're
// never pruned mid-use; only genuinely idle keys are reclaimed.
func (rl *RateLimiter) janitor() {
	ticker := time.NewTicker(rl.idleTTL)
	defer ticker.Stop()
	for range ticker.C {
		cutoff := rl.now().Add(-rl.idleTTL)
		rl.mu.Lock()
		for k, w := range rl.windows {
			if w.start.Before(cutoff) {
				delete(rl.windows, k)
			}
		}
		rl.mu.Unlock()
	}
}
