package repository

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"subscriptions_analyze/internal/platform/database"
	"subscriptions_analyze/internal/transactions/domain"
)

type transactionRepo struct{ db database.Executor }

func NewTransactionRepository(db database.Executor) domain.TransactionRepository {
	return &transactionRepo{db: db}
}

func mapErr(err error) error { return database.MapErr(err, domain.ErrNotFound, domain.ErrConflict) }

func (r *transactionRepo) CreateBatch(ctx context.Context, txs []domain.Transaction) error {
	if len(txs) == 0 {
		return nil
	}
	const q = `
		INSERT INTO transactions
			(id, user_id, card_id, merchant_id, amount, currency, transaction_date, category,
			 is_synthetic, transaction_type, status)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)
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
		if t.Type == "" {
			t.Type = domain.TransactionTypeDebit
		}
		if t.Status == "" {
			t.Status = domain.TransactionStatusCompleted
		}
		batch.Queue(q, t.ID, t.UserID, t.CardID, t.MerchantID, t.Amount, t.Currency,
			t.TransactionDate, t.Category, t.IsSynthetic, t.Type, t.Status)
	}

	br := r.db.DB(ctx).SendBatch(ctx, batch)
	defer func() { _ = br.Close() }()
	for i := range txs {
		if err := br.QueryRow().Scan(&txs[i].CreatedAt); err != nil {
			return fmt.Errorf("insert transaction #%d: %w", i, mapErr(err))
		}
	}
	return nil
}

func (r *transactionRepo) ListByUser(ctx context.Context, userID uuid.UUID) ([]domain.Transaction, error) {
	rows, err := r.db.DB(ctx).Query(ctx, `
		SELECT t.id, t.user_id, t.card_id, t.merchant_id, m.name, t.amount, t.currency,
		       t.transaction_date, t.category, t.is_synthetic, t.created_at,
		       t.transaction_type, t.status
		FROM transactions t
		JOIN merchants m ON m.id = t.merchant_id
		WHERE t.user_id = $1
		ORDER BY m.name, t.transaction_date`, userID)
	if err != nil {
		return nil, mapErr(err)
	}
	defer rows.Close()

	var out []domain.Transaction
	for rows.Next() {
		var t domain.Transaction
		if err := rows.Scan(&t.ID, &t.UserID, &t.CardID, &t.MerchantID, &t.MerchantName, &t.Amount,
			&t.Currency, &t.TransactionDate, &t.Category, &t.IsSynthetic, &t.CreatedAt,
			&t.Type, &t.Status); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

func (r *transactionRepo) CountByUser(ctx context.Context, userID uuid.UUID) (int64, error) {
	var n int64
	err := r.db.DB(ctx).QueryRow(ctx,
		`SELECT COUNT(*) FROM transactions WHERE user_id = $1`, userID).Scan(&n)
	return n, mapErr(err)
}

func (r *transactionRepo) DeleteSyntheticByUser(ctx context.Context, userID uuid.UUID) (int64, error) {
	tag, err := r.db.DB(ctx).Exec(ctx,
		`DELETE FROM transactions WHERE user_id = $1 AND is_synthetic`, userID)
	if err != nil {
		return 0, mapErr(err)
	}
	return tag.RowsAffected(), nil
}

func (r *transactionRepo) List(ctx context.Context, userID uuid.UUID, f domain.TransactionFilter) ([]domain.Transaction, error) {
	where := []string{"t.user_id = $1"}
	args := []any{userID}
	add := func(cond string, v any) {
		args = append(args, v)
		where = append(where, fmt.Sprintf(cond, len(args)))
	}
	if f.CardID != nil {
		add("t.card_id = $%d", *f.CardID)
	}
	if f.From != nil {
		add("t.transaction_date >= $%d", *f.From)
	}
	if f.To != nil {
		add("t.transaction_date <= $%d", *f.To)
	}
	limit := f.Limit
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	args = append(args, limit, max(f.Offset, 0))

	q := `
		SELECT t.id, t.user_id, t.card_id, t.merchant_id, m.name, t.amount, t.currency,
		       t.transaction_date, t.category, t.is_synthetic, t.created_at,
		       t.transaction_type, t.status
		FROM transactions t
		JOIN merchants m ON m.id = t.merchant_id
		WHERE ` + strings.Join(where, " AND ") +
		fmt.Sprintf(" ORDER BY t.transaction_date DESC, t.created_at DESC, t.id LIMIT $%d OFFSET $%d", len(args)-1, len(args))

	rows, err := r.db.DB(ctx).Query(ctx, q, args...)
	if err != nil {
		return nil, mapErr(err)
	}
	defer rows.Close()

	out := []domain.Transaction{}
	for rows.Next() {
		var t domain.Transaction
		if err := rows.Scan(&t.ID, &t.UserID, &t.CardID, &t.MerchantID, &t.MerchantName, &t.Amount,
			&t.Currency, &t.TransactionDate, &t.Category, &t.IsSynthetic, &t.CreatedAt,
			&t.Type, &t.Status); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

func (r *transactionRepo) Delete(ctx context.Context, userID, id uuid.UUID) error {
	tag, err := r.db.DB(ctx).Exec(ctx, `DELETE FROM transactions WHERE id = $1 AND user_id = $2`, id, userID)
	if err != nil {
		return mapErr(err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *transactionRepo) MerchantNamesByUser(ctx context.Context, userID uuid.UUID) ([]string, error) {
	rows, err := r.db.DB(ctx).Query(ctx, `
		SELECT DISTINCT m.name FROM transactions t
		JOIN merchants m ON m.id = t.merchant_id WHERE t.user_id = $1`, userID)
	if err != nil {
		return nil, mapErr(err)
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var n string
		if err := rows.Scan(&n); err != nil {
			return nil, err
		}
		out = append(out, n)
	}
	return out, rows.Err()
}
