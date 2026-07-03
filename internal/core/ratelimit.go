package core

import (
	"sync"
	"time"
)

// RateLimiter is an in-memory, per-key token bucket used to throttle abusive
// senders before their messages reach the (paid) Foundry AI calls or the DB.
//
// It is process-local: with a single Container App replica that's exactly the
// blast radius we care about. If the app is ever scaled horizontally each
// replica keeps its own buckets, so the effective limit becomes perMinute ×
// replicas — acceptable for basic spam/DoS protection, but swap in a shared
// store (e.g. Redis) if strict global limits ever matter.
type RateLimiter struct {
	mu       sync.Mutex
	buckets  map[string]*tokenBucket
	capacity float64       // max tokens (also the burst size)
	refill   float64       // tokens added per second
	idleTTL  time.Duration // buckets untouched for longer than this are pruned
	now      func() time.Time
}

type tokenBucket struct {
	tokens   float64
	lastSeen time.Time
	warned   bool // whether the "slow down" notice was already sent this streak
}

// NewRateLimiter builds a limiter allowing a sustained rate of perMinute
// messages per key, with a burst capacity of `burst` messages back-to-back.
// A background janitor prunes idle buckets so memory can't grow without bound.
//
// Burst is decoupled from rate specifically for WhatsApp: Meta enforces its own
// outbound "pair rate limit" (#131056) that trips after only a handful of
// replies to the same user within a few seconds. Keeping `burst` small (below
// that threshold) makes OUR limiter engage first — so we can deliver a single
// "slow down" notice while we still have outbound budget, then go quiet, instead
// of machine-gunning replies that Meta rejects (and paying for the AI call on
// each one).
//
// perMinute <= 0 returns nil, meaning "disabled" — callers must nil-check.
// burst <= 0 falls back to perMinute (the old coupled behavior).
func NewRateLimiter(perMinute, burst int) *RateLimiter {
	if perMinute <= 0 {
		return nil
	}
	if burst <= 0 {
		burst = perMinute
	}
	rl := &RateLimiter{
		buckets:  make(map[string]*tokenBucket),
		capacity: float64(burst),
		refill:   float64(perMinute) / 60.0,
		idleTTL:  10 * time.Minute,
		now:      time.Now,
	}
	go rl.janitor()
	return rl
}

// Allow consumes one token for key. It returns whether the message is allowed
// and, when it is NOT, firstBlock=true exactly once per blocked streak so the
// caller can warn the user a single time instead of on every dropped message
// (which would turn the bot into its own amplifier).
func (rl *RateLimiter) Allow(key string) (allowed bool, firstBlock bool) {
	if rl == nil {
		return true, false
	}

	rl.mu.Lock()
	defer rl.mu.Unlock()

	now := rl.now()
	b, ok := rl.buckets[key]
	if !ok {
		b = &tokenBucket{tokens: rl.capacity, lastSeen: now}
		rl.buckets[key] = b
	}

	// Refill proportional to elapsed time, capped at capacity.
	elapsed := now.Sub(b.lastSeen).Seconds()
	if elapsed > 0 {
		b.tokens = minFloat(rl.capacity, b.tokens+elapsed*rl.refill)
	}
	b.lastSeen = now

	if b.tokens >= 1 {
		b.tokens--
		b.warned = false // recovered: allow a fresh warning next time they overflow
		return true, false
	}

	// Out of tokens — block. Warn only on the first block of this streak.
	if !b.warned {
		b.warned = true
		return false, true
	}
	return false, false
}

// janitor periodically drops buckets that haven't been touched recently.
func (rl *RateLimiter) janitor() {
	ticker := time.NewTicker(rl.idleTTL)
	defer ticker.Stop()
	for range ticker.C {
		cutoff := rl.now().Add(-rl.idleTTL)
		rl.mu.Lock()
		for k, b := range rl.buckets {
			if b.lastSeen.Before(cutoff) {
				delete(rl.buckets, k)
			}
		}
		rl.mu.Unlock()
	}
}

func minFloat(a, b float64) float64 {
	if a < b {
		return a
	}
	return b
}
