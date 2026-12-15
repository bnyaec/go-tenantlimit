package tenantlimit

import (
	"sync"
	"time"
)

// TokenBucket is a concurrency-safe token bucket limiter keyed by tenant.
type TokenBucket struct {
	mu      sync.Mutex
	rate    int
	burst   int
	tenants map[string]*bucket
	now     func() time.Time
}

type bucket struct {
	tokens float64
	last   time.Time
}

// NewTokenBucket returns a limiter that allows ratePerSecond requests per
// tenant with bursts up to burst requests.
func NewTokenBucket(ratePerSecond, burst int) *TokenBucket {
	if ratePerSecond < 1 {
		ratePerSecond = 1
	}
	if burst < ratePerSecond {
		burst = ratePerSecond
	}
	return &TokenBucket{
		rate:    ratePerSecond,
		burst:   burst,
		tenants: make(map[string]*bucket),
		now:     time.Now,
	}
}

// Allow reports whether tenant may make one request at the current time.
func (l *TokenBucket) Allow(tenant string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := l.now()
	b, ok := l.tenants[tenant]
	if !ok {
		b = &bucket{tokens: float64(l.burst), last: now}
		l.tenants[tenant] = b
	}

	elapsed := now.Sub(b.last).Seconds()
	if elapsed > 0 {
		b.tokens += elapsed * float64(l.rate)
		if b.tokens > float64(l.burst) {
			b.tokens = float64(l.burst)
		}
		b.last = now
	}

	if b.tokens < 1 {
		return false
	}
	b.tokens--
	return true
}
