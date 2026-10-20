package memory

import (
	"context"
	"sync"
	"time"

	"subscriptions_analyze/internal/auth/domain"
	"subscriptions_analyze/internal/platform/clock"
)

type counter struct {
	n   int64
	exp time.Time
}

// Счётчики с окном INCR+EXPIRE
type Limiter struct {
	clock clock.Clock
	mu    sync.Mutex
	m     map[string]counter
}

var _ domain.RateLimiter = (*Limiter)(nil)

func NewLimiter(c clock.Clock) *Limiter { return &Limiter{clock: c, m: make(map[string]counter)} }

func (l *Limiter) Incr(_ context.Context, key string, window time.Duration) (int64, time.Duration, error) {
	now := l.clock.Now()
	l.mu.Lock()
	defer l.mu.Unlock()
	if len(l.m) > 8192 {
		for k, c := range l.m {
			if !c.exp.After(now) {
				delete(l.m, k)
			}
		}
	}
	c, ok := l.m[key]
	if !ok || !c.exp.After(now) {
		c = counter{exp: now.Add(window)}
	}
	c.n++
	l.m[key] = c
	return c.n, c.exp.Sub(now), nil
}

func (l *Limiter) Count(_ context.Context, key string) (int64, time.Duration, error) {
	now := l.clock.Now()
	l.mu.Lock()
	defer l.mu.Unlock()
	c, ok := l.m[key]
	if !ok || !c.exp.After(now) {
		return 0, 0, nil
	}
	return c.n, c.exp.Sub(now), nil
}

func (l *Limiter) Reset(_ context.Context, key string) error {
	l.mu.Lock()
	delete(l.m, key)
	l.mu.Unlock()
	return nil
}
