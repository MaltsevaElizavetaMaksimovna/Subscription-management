package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"subscriptions_analyze/internal/entities"
)

type amountHistoryRepo struct{ db DBTX }

const ahCols = `id, subscription_id, transaction_id, amount, currency, charged_at, source, created_at`

func scanHistory(r rowScanner) (*entities.AmountHistory, error) {
	var h entities.AmountHistory
	if err := r.Scan(&h.ID, &h.SubscriptionID, &h.TransactionID, &h.Amount, &h.Currency,
		&h.ChargedAt, &h.Source, &h.CreatedAt); err != nil {
		return nil, mapErr(err)
	}
	return &h, nil
}

func (r *amountHistoryRepo) Upsert(ctx context.Context, h *entities.AmountHistory) error {
	if h.ID == uuid.Nil {
		h.ID = uuid.New()
	}
	if h.Currency == "" {
		h.Currency = "RUB"
	}
	if h.Source == "" {
		h.Source = entities.SourceDetected
	}

	// Разные conflict target для записей с транзакцией и ручных (без неё).
	conflict := `ON CONFLICT (subscription_id, transaction_id)`
	if h.TransactionID == nil {
		conflict = `ON CONFLICT (subscription_id, charged_at) WHERE transaction_id IS NULL`
	}

	err := r.db.QueryRow(ctx, `
		INSERT INTO subscription_amount_history
			(id, subscription_id, transaction_id, amount, currency, charged_at, source)
		VALUES ($1,$2,$3,$4,$5,$6,$7) `+conflict+` DO UPDATE SET
			amount     = EXCLUDED.amount,
			charged_at = EXCLUDED.charged_at,
			source     = EXCLUDED.source
		RETURNING id, created_at`,
		h.ID, h.SubscriptionID, h.TransactionID, h.Amount, h.Currency, h.ChargedAt, h.Source,
	).Scan(&h.ID, &h.CreatedAt)
	return mapErr(err)
}

func (r *amountHistoryRepo) ListBySubscription(ctx context.Context, subscriptionID uuid.UUID) ([]entities.AmountHistory, error) {
	rows, err := r.db.Query(ctx,
		`SELECT `+ahCols+` FROM subscription_amount_history
		 WHERE subscription_id = $1 ORDER BY charged_at`, subscriptionID)
	if err != nil {
		return nil, mapErr(err)
	}
	defer rows.Close()

	var out []entities.AmountHistory
	for rows.Next() {
		h, err := scanHistory(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *h)
	}
	return out, rows.Err()
}

func (r *amountHistoryRepo) GetLast(ctx context.Context, subscriptionID uuid.UUID) (*entities.AmountHistory, error) {
	return scanHistory(r.db.QueryRow(ctx,
		`SELECT `+ahCols+` FROM subscription_amount_history
		 WHERE subscription_id = $1 ORDER BY charged_at DESC LIMIT 1`, subscriptionID))
}

// Stats считает count / avg / σ (генеральное СКО) прямо в БД - без парсинга JSONB.
func (r *amountHistoryRepo) Stats(ctx context.Context, subscriptionID uuid.UUID) (entities.AmountStats, error) {
	var st entities.AmountStats
	var mean, std decimal.NullDecimal
	err := r.db.QueryRow(ctx, `
		SELECT COUNT(*), AVG(amount), STDDEV_POP(amount)
		FROM subscription_amount_history WHERE subscription_id = $1`, subscriptionID,
	).Scan(&st.Count, &mean, &std)
	if err != nil {
		return st, mapErr(err)
	}
	st.Mean, st.StdDev = mean.Decimal, std.Decimal // NULL → 0
	return st, nil
}
