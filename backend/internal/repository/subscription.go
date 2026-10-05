package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"subscriptions_analyze/internal/entities"
)

type subscriptionRepo struct{ db DBTX }

const subSelect = `
	SELECT s.id, s.user_id, s.merchant_id, m.name, s.status, s.confidence_score, s.cadence,
	       s.typical_amount, s.next_expected_date, s.first_seen_date, s.last_seen_date,
	       s.explanation, s.created_at, s.updated_at
	FROM subscriptions s
	JOIN merchants m ON m.id = s.merchant_id`

func scanSubscription(r rowScanner) (*entities.Subscription, error) {
	var s entities.Subscription
	err := r.Scan(&s.ID, &s.UserID, &s.MerchantID, &s.MerchantName, &s.Status, &s.ConfidenceScore,
		&s.Cadence, &s.TypicalAmount, &s.NextExpectedDate, &s.FirstSeenDate, &s.LastSeenDate,
		&s.Explanation, &s.CreatedAt, &s.UpdatedAt)
	if err != nil {
		return nil, mapErr(err)
	}
	return &s, nil
}

func (r *subscriptionRepo) Upsert(ctx context.Context, s *entities.Subscription) error {
	if s.ID == uuid.Nil {
		s.ID = uuid.New()
	}
	if s.Status == "" {
		s.Status = entities.StatusPending
	}
	if len(s.Explanation) == 0 {
		s.Explanation = json.RawMessage(`{}`)
	}

	// status в DO UPDATE намеренно не трогаем: решения пользователя
	// (rejected / hidden / active) переживают повторный пересчёт.
	err := r.db.QueryRow(ctx, `
		INSERT INTO subscriptions
			(id, user_id, merchant_id, status, confidence_score, cadence, typical_amount,
			 next_expected_date, first_seen_date, last_seen_date, explanation)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)
		ON CONFLICT (user_id, merchant_id, cadence) DO UPDATE SET
			confidence_score   = EXCLUDED.confidence_score,
			typical_amount     = EXCLUDED.typical_amount,
			next_expected_date = EXCLUDED.next_expected_date,
			first_seen_date    = LEAST(subscriptions.first_seen_date, EXCLUDED.first_seen_date),
			last_seen_date     = GREATEST(subscriptions.last_seen_date, EXCLUDED.last_seen_date),
			explanation        = EXCLUDED.explanation,
			updated_at         = now()
		RETURNING id, status, first_seen_date, last_seen_date, created_at, updated_at`,
		s.ID, s.UserID, s.MerchantID, s.Status, s.ConfidenceScore, s.Cadence, s.TypicalAmount,
		s.NextExpectedDate, s.FirstSeenDate, s.LastSeenDate, s.Explanation,
	).Scan(&s.ID, &s.Status, &s.FirstSeenDate, &s.LastSeenDate, &s.CreatedAt, &s.UpdatedAt)
	return mapErr(err)
}

func (r *subscriptionRepo) GetByID(ctx context.Context, userID, id uuid.UUID) (*entities.Subscription, error) {
	return scanSubscription(r.db.QueryRow(ctx,
		subSelect+` WHERE s.id = $1 AND s.user_id = $2`, id, userID))
}

func (r *subscriptionRepo) List(ctx context.Context, userID uuid.UUID, f SubscriptionFilter) ([]entities.Subscription, error) {
	where := []string{"s.user_id = $1"}
	args := []any{userID}
	add := func(cond string, v any) {
		args = append(args, v)
		where = append(where, fmt.Sprintf(cond, len(args)))
	}
	if f.Status != nil {
		add("s.status = $%d", *f.Status)
	}
	if f.Cadence != nil {
		add("s.cadence = $%d", *f.Cadence)
	}
	if f.MinConfidence != nil {
		add("s.confidence_score >= $%d", *f.MinConfidence)
	}
	limit := f.Limit
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	args = append(args, limit, max(f.Offset, 0))

	q := subSelect + " WHERE " + strings.Join(where, " AND ") +
		fmt.Sprintf(" ORDER BY s.confidence_score DESC, s.next_expected_date, s.id LIMIT $%d OFFSET $%d",
			len(args)-1, len(args))

	rows, err := r.db.Query(ctx, q, args...)
	if err != nil {
		return nil, mapErr(err)
	}
	defer rows.Close()

	var out []entities.Subscription
	for rows.Next() {
		s, err := scanSubscription(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *s)
	}
	return out, rows.Err()
}

func (r *subscriptionRepo) Update(ctx context.Context, userID, id uuid.UUID, u SubscriptionUpdate) error {
	var amount decimal.NullDecimal
	if u.TypicalAmount != nil {
		amount = decimal.NullDecimal{Decimal: *u.TypicalAmount, Valid: true}
	}
	tag, err := r.db.Exec(ctx, `
		UPDATE subscriptions SET
			typical_amount     = COALESCE($3, typical_amount),
			next_expected_date = COALESCE($4, next_expected_date),
			status             = COALESCE($5, status),
			updated_at         = now()
		WHERE id = $1 AND user_id = $2`,
		id, userID, amount, u.NextExpectedDate, u.Status)
	if err != nil {
		return mapErr(err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *subscriptionRepo) Delete(ctx context.Context, userID, id uuid.UUID) error {
	tag, err := r.db.Exec(ctx, `DELETE FROM subscriptions WHERE id = $1 AND user_id = $2`, id, userID)
	if err != nil {
		return mapErr(err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
