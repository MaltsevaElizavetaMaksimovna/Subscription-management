package repository

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"subscriptions_analyze/internal/entities"
)

type transactionRepo struct{ db DBTX }

func (r *transactionRepo) CreateBatch(ctx context.Context, txs []entities.Transaction) error {
	if len(txs) == 0 {
		return nil
	}
	const q = `
		INSERT INTO transactions
			(id, user_id, merchant_id, amount, currency, transaction_date, category, is_synthetic)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8)
		RETURNING created_at`

	batch := &pgx.Batch{}
	for i := range txs {
		t := &txs[i]
		if t.ID == uuid.Nil {
			t.ID = uuid.New()
		}
		if t.Currency == "" {
			t.Currency = "RUB"
		}
		batch.Queue(q, t.ID, t.UserID, t.MerchantID, t.Amount, t.Currency,
			t.TransactionDate, t.Category, t.IsSynthetic)
	}

	br := r.db.SendBatch(ctx, batch)
	defer br.Close()
	for i := range txs {
		if err := br.QueryRow().Scan(&txs[i].CreatedAt); err != nil {
			return fmt.Errorf("insert transaction #%d: %w", i, mapErr(err))
		}
	}
	return nil
}

func (r *transactionRepo) ListByUser(ctx context.Context, userID uuid.UUID) ([]entities.Transaction, error) {
	rows, err := r.db.Query(ctx, `
		SELECT t.id, t.user_id, t.merchant_id, m.name, t.amount, t.currency,
		       t.transaction_date, t.category, t.is_synthetic, t.created_at
		FROM transactions t
		JOIN merchants m ON m.id = t.merchant_id
		WHERE t.user_id = $1
		ORDER BY m.name, t.transaction_date`, userID)
	if err != nil {
		return nil, mapErr(err)
	}
	defer rows.Close()

	var out []entities.Transaction
	for rows.Next() {
		var t entities.Transaction
		if err := rows.Scan(&t.ID, &t.UserID, &t.MerchantID, &t.MerchantName, &t.Amount,
			&t.Currency, &t.TransactionDate, &t.Category, &t.IsSynthetic, &t.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

func (r *transactionRepo) DeleteSyntheticByUser(ctx context.Context, userID uuid.UUID) (int64, error) {
	tag, err := r.db.Exec(ctx,
		`DELETE FROM transactions WHERE user_id = $1 AND is_synthetic`, userID)
	if err != nil {
		return 0, mapErr(err)
	}
	return tag.RowsAffected(), nil
}
