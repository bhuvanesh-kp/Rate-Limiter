package limiter

import (
	"sync"
	"time"
)

type TokenBucket struct {
	capacity   int
	refillRate int
	lastRefill time.Time
	tokens     int
	mu         sync.Mutex
}

func NewTokenBucket(capitity, refillRate int) *TokenBucket {
	return &TokenBucket{
		capacity:   capitity,
		refillRate: refillRate,
		tokens:     capitity,
		lastRefill: time.Now(),
	}
}

func (tb *TokenBucket) refill() {
	now := time.Now()
	elapsedTime := now.Sub(tb.lastRefill).Seconds()
	newTokens := int(elapsedTime * float64(tb.refillRate))

	if newTokens > 0 {
		tb.tokens = min(tb.capacity, newTokens+tb.tokens)
		tb.lastRefill = now
	}
}

func (tb *TokenBucket) allow() bool {
	tb.mu.Lock()
	defer tb.mu.Unlock()

	tb.refill()

	if tb.tokens > 0 {
		tb.tokens--
		return true
	}

	return false
}
