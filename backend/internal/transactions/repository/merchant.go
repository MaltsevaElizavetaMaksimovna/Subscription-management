package repository

import (
	"context"

	"github.com/google/uuid"

	"subscriptions_analyze/internal/platform/database"
	"subscriptions_analyze/internal/transactions/domain"
)

type merchantRepo struct{ db database.Executor }

// Создаёт репозиторий получателей платежей.
func NewMerchantRepository(db database.Executor) domain.MerchantRepository {
	return &merchantRepo{db: db}
}

func (r *merchantRepo) GetOrCreateByName(ctx context.Context, name string) (*domain.Merchant, error) {
	m := domain.Merchant{ID: uuid.New(), Name: name, NormalizedName: domain.NormalizeMerchantName(name)}
	// DO UPDATE (а не do nothing), чтобы RETURNING всегда вернул существующую строку.
	err := r.db.DB(ctx).QueryRow(ctx, `
		INSERT INTO merchants (id, name, normalized_name) VALUES ($1, $2, $3)
		ON CONFLICT (name) DO UPDATE SET normalized_name = EXCLUDED.normalized_name
		RETURNING id, name, normalized_name, icon_url, created_at`, m.ID, m.Name, m.NormalizedName,
	).Scan(&m.ID, &m.Name, &m.NormalizedName, &m.IconURL, &m.CreatedAt)
	if err != nil {
		return nil, mapErr(err)
	}
	return &m, nil
}

func (r *merchantRepo) GetByID(ctx context.Context, id uuid.UUID) (*domain.Merchant, error) {
	var m domain.Merchant
	err := r.db.DB(ctx).QueryRow(ctx, `SELECT id, name, normalized_name, icon_url, created_at FROM merchants WHERE id = $1`, id).
		Scan(&m.ID, &m.Name, &m.NormalizedName, &m.IconURL, &m.CreatedAt)
	if err != nil {
		return nil, mapErr(err)
	}
	return &m, nil
}
