// Package clock — инъектируемые часы: бизнес-логика не вызывает time.Now напрямую.
package clock

import (
	"sync"
	"time"
)

// Clock возвращает текущее время (всегда UTC).
type Clock interface {
	Now() time.Time
}

// System — реальные часы.
type System struct{}

func (System) Now() time.Time { return time.Now().UTC() }

// Fake — управляемые часы для тестов.
type Fake struct {
	mu sync.Mutex
	t  time.Time
}

func NewFake(t time.Time) *Fake { return &Fake{t: t.UTC()} }

func (f *Fake) Now() time.Time {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.t
}

func (f *Fake) Advance(d time.Duration) {
	f.mu.Lock()
	f.t = f.t.Add(d)
	f.mu.Unlock()
}
