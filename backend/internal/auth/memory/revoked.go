// Package memory — in-memory реализации портов auth (RateLimiter, RevokedSIDStore).
// Работают в пределах одного процесса; в целевой схеме заменяются Redis-реализациями
// тех же интерфейсов без изменения use case-ов.
package memory

import (
	"context"
	"sync"
	"time"

	"github.com/google/uuid"

	"subscriptions_analyze/internal/auth/domain"
	"subscriptions_analyze/internal/platform/clock"
)

// RevokedStore — список отозванных sid с TTL.
type RevokedStore struct {
	clock clock.Clock
	mu    sync.Mutex
	m     map[uuid.UUID]time.Time
}

var _ domain.RevokedSIDStore = (*RevokedStore)(nil)

func NewRevokedStore(c clock.Clock) *RevokedStore {
	return &RevokedStore{clock: c, m: make(map[uuid.UUID]time.Time)}
}

func (s *RevokedStore) Revoke(_ context.Context, sid uuid.UUID, ttl time.Duration) error {
	now := s.clock.Now()
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.m) > 409 { // ленивая чистка просроченных записей
		for k, exp := range s.m {
			if !exp.After(now) {
				delete(s.m, k)
			}
		}
	}
	s.m[sid] = now.Add(ttl)
	return nil
}

func (s *RevokedStore) IsRevoked(_ context.Context, sid uuid.UUID) (bool, error) {
	now := s.clock.Now()
	s.mu.Lock()
	defer s.mu.Unlock()
	exp, ok := s.m[sid]
	if !ok {
		return false, nil
	}
	if !exp.After(now) {
		delete(s.m, sid)
		return false, nil
	}
	return true, nil
}
