package usecase

import (
	"context"
	"log/slog"
	"time"

	"subscriptions_analyze/internal/auth/domain"
	"subscriptions_analyze/internal/platform/clock"
)

// DefaultCleanupRetention — сколько хранить refresh_sessions после истечения expires_at.
const DefaultCleanupRetention = 7 * 24 * time.Hour

// Cleaner удаляет давно истёкшие refresh-сессии. Под pg_try_advisory_xact_lock, поэтому
// при нескольких репликах работу выполняет только одна.
type Cleaner struct {
	Tx        domain.TxRunner
	Sessions  domain.SessionRepository
	Clock     clock.Clock
	Log       *slog.Logger
	Retention time.Duration
}

// RunOnce выполняет одну очистку. ran=false, если блокировку держит другая реплика.
func (c *Cleaner) RunOnce(ctx context.Context) (deleted int64, ran bool, err error) {
	retention := c.Retention
	if retention <= 0 {
		retention = DefaultCleanupRetention
	}
	err = c.Tx.WithTx(ctx, func(ctx context.Context) error {
		ok, err := c.Sessions.TryCleanupLock(ctx)
		if err != nil || !ok {
			return err
		}
		ran = true
		deleted, err = c.Sessions.DeleteExpired(ctx, c.Clock.Now().Add(-retention))
		return err
	})
	return deleted, ran, err
}

// Run запускает очистку раз в interval до отмены ctx.
func (c *Cleaner) Run(ctx context.Context, interval time.Duration) {
	t := time.NewTicker(interval)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			n, ran, err := c.RunOnce(ctx)
			switch {
			case err != nil:
				c.Log.ErrorContext(ctx, "refresh sessions cleanup failed", "error", err)
			case ran:
				c.Log.InfoContext(ctx, "refresh sessions cleanup done", "deleted", n)
			}
		}
	}
}
