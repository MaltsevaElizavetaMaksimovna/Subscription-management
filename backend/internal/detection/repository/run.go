// Package repository (detection) - PostgreSQL-реализация detection/domain.RunRepository.
package repository

import (
	"context"
	"time"

	"github.com/google/uuid"

	"subscriptions_analyze/internal/detection/domain"
	"subscriptions_analyze/internal/platform/database"
)

type runRepo struct{ db database.Executor }

// NewRunRepository создаёт репозиторий запусков поиска.
func NewRunRepository(db database.Executor) domain.RunRepository { return &runRepo{db: db} }

func mapErr(err error) error { return database.MapErr(err, domain.ErrNotFound, domain.ErrNotFound) }

const runCols = `id, user_id, card_id, status, started_at, finished_at, found, error`

type rowScanner interface{ Scan(dest ...any) error }

func scanRun(r rowScanner) (*domain.Run, error) {
	var run domain.Run
	if err := r.Scan(&run.ID, &run.UserID, &run.CardID, &run.Status, &run.StartedAt,
		&run.FinishedAt, &run.Found, &run.Error); err != nil {
		return nil, mapErr(err)
	}
	return &run, nil
}

func (r *runRepo) CreateIfNoActive(ctx context.Context, run *domain.Run) (bool, error) {
	if run.ID == uuid.Nil {
		run.ID = uuid.New()
	}
	run.Status = domain.StatusQueued
	tag, err := r.db.DB(ctx).Exec(ctx, `
		INSERT INTO detection_runs (id, user_id, card_id, status, started_at)
		VALUES ($1, $2, $3, 'queued', $4)
		ON CONFLICT (user_id) WHERE status IN ('queued', 'running') DO NOTHING`,
		run.ID, run.UserID, run.CardID, run.StartedAt)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() == 1, nil
}

func (r *runRepo) GetActive(ctx context.Context, userID uuid.UUID) (*domain.Run, error) {
	return scanRun(r.db.DB(ctx).QueryRow(ctx, `
		SELECT `+runCols+` FROM detection_runs
		WHERE user_id = $1 AND status IN ('queued', 'running')`, userID))
}

func (r *runRepo) GetLatest(ctx context.Context, userID uuid.UUID) (*domain.Run, error) {
	return scanRun(r.db.DB(ctx).QueryRow(ctx, `
		SELECT `+runCols+` FROM detection_runs
		WHERE user_id = $1 ORDER BY started_at DESC, id LIMIT 1`, userID))
}

func (r *runRepo) Claim(ctx context.Context, id uuid.UUID) (*domain.Run, error) {
	return scanRun(r.db.DB(ctx).QueryRow(ctx, `
		UPDATE detection_runs SET status = 'running'
		WHERE id = $1 AND status = 'queued'
		RETURNING `+runCols, id))
}

func (r *runRepo) Finish(ctx context.Context, id uuid.UUID, found int, at time.Time) error {
	tag, err := r.db.DB(ctx).Exec(ctx, `
		UPDATE detection_runs SET status = 'done', finished_at = $2, found = $3, error = NULL
		WHERE id = $1 AND status = 'running'`, id, at, found)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *runRepo) Fail(ctx context.Context, id uuid.UUID, msg string, at time.Time) error {
	tag, err := r.db.DB(ctx).Exec(ctx, `
		UPDATE detection_runs SET status = 'failed', finished_at = $2, error = $3
		WHERE id = $1 AND status IN ('queued', 'running')`, id, at, msg)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *runRepo) FailAllActive(ctx context.Context, msg string, at time.Time) (int64, error) {
	tag, err := r.db.DB(ctx).Exec(ctx, `
		UPDATE detection_runs SET status = 'failed', finished_at = $1, error = $2
		WHERE status IN ('queued', 'running')`, at, msg)
	if err != nil {
		return 0, err
	}
	return tag.RowsAffected(), nil
}
