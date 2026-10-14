package repository

import (
	"context"

	"github.com/google/uuid"

	"subscriptions_analyze/internal/entities"
)

type merchantRepo struct{ db DBTX }

func (r *merchantRepo) GetOrCreateByName(ctx context.Context, name string) (*entities.Merchant, error) {
	m := entities.Merchant{ID: uuid.New(), Name: name}
	// DO UPDATE (а не DO NOTHING), чтобы RETURNING всегда вернул существующую строку.
	err := r.db.QueryRow(ctx, `
		INSERT INTO merchants (id, name) VALUES ($1, $2)
		ON CONFLICT (name) DO UPDATE SET name = EXCLUDED.name
		RETURNING id, name, created_at`, m.ID, m.Name,
	).Scan(&m.ID, &m.Name, &m.CreatedAt)
	if err != nil {
		return nil, mapErr(err)
	}
	return &m, nil
}

func (r *merchantRepo) GetByID(ctx context.Context, id uuid.UUID) (*entities.Merchant, error) {
	var m entities.Merchant
	err := r.db.QueryRow(ctx, `SELECT id, name, created_at FROM merchants WHERE id = $1`, id).
		Scan(&m.ID, &m.Name, &m.CreatedAt)
	if err != nil {
		return nil, mapErr(err)
	}
	return &m, nil
}
