package limiter

import "sync"

type IpRateLimiter struct {
	buckets    sync.Map
	refillRate int
	capacity   int
}

func NewIpRateLimiter(refillRate int, capacity int) *IpRateLimiter {
	return &IpRateLimiter{
		refillRate: refillRate,
		capacity:   capacity,
	}
}

func (rl *IpRateLimiter) getBucket(ip string) *TokenBucket {
	if bucket, ok := rl.buckets.Load(ip); ok {
		return bucket.(*TokenBucket)
	}

	tb := NewTokenBucket(rl.capacity, rl.refillRate)
	actual, _ := rl.buckets.LoadOrStore(ip, tb)
	return actual.(*TokenBucket)
}

func (rl *IpRateLimiter) Allow(ip string) bool {
	return rl.getBucket(ip).allow()
}
