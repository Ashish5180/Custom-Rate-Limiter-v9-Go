package limiter

import (
	"sync"
	"time"
)

type TokenBucket struct {
	capacity   float64    // 20 — max tokens
	tokens     float64    // current tokens available
	refillRate float64    // 10 — tokens per second
	lastRefill time.Time  // when did we last add tokens
	mu         sync.Mutex // prevents race conditions
}

// NewTokenBucket initializes and returns a full token bucket

func NewTokenBucket(capacity, refillRate float64) *TokenBucket {
	return &TokenBucket{
		capacity:   capacity,
		tokens:     capacity, // start full
		refillRate: refillRate,
		lastRefill: time.Now(),
	}
}

// Allow checks if a request can proceed and updates the token count

func (tb *TokenBucket) Allow() bool {
	tb.mu.Lock()
	defer tb.mu.Unlock()

	// Refill Tokens based on elapsed time
	now := time.Now()
	elapsed := now.Sub(tb.lastRefill).Seconds()
	tb.tokens += elapsed * tb.refillRate
	if tb.tokens > tb.capacity {
		tb.tokens = tb.capacity // cap tokens at max capacity
	}
	tb.lastRefill = now

	if tb.tokens >= 1 {
		tb.tokens -= 1 // consume a token
		return true    // allow request
	}
	return false // reject request, not enough tokens

}
