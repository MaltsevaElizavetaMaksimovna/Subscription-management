// Package repository (subscriptions) — PostgreSQL-реализации портов subscriptions/domain.
package repository

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"subscriptions_analyze/internal/platform/database"
	"subscriptions_analyze/internal/subscriptions/domain"
)

type subscriptionRepo struct{ db database.Executor }

// NewSubscriptionRepository создаёт репозиторий подписок.
func NewSubscriptionRepository(db database.Executor) domain.SubscriptionRepository {
	return &subscriptionRepo{db: db}
}

func mapErr(err error) error { return database.MapErr(err, domain.ErrNotFound, domain.ErrConflict) }

type rowScanner interface{ Scan(dest ...any) error }

const subSelect = `
	SELECT s.id, s.user_id, s.card_id, s.merchant_id, m.name, m.icon_url, s.state, s.previous_state, s.title,
	       s.is_manual, s.is_trial,
	       s.confidence_score, s.cadence, s.typical_amount, s.previous_amount, s.currency, s.card_last4,
	       s.next_expected_date, s.first_seen_date, s.last_seen_date, s.explanation, s.created_at, s.updated_at
	FROM subscriptions s
	JOIN merchants m ON m.id = s.merchant_id`

func scanSubscription(r rowScanner) (*domain.Subscription, error) {
	var s domain.Subscription
	var prev decimal.NullDecimal
	err := r.Scan(&s.ID, &s.UserID, &s.CardID, &s.MerchantID, &s.MerchantName, &s.MerchantIcon, &s.State,
		&s.PreviousState, &s.Title, &s.IsManual, &s.IsTrial, &s.ConfidenceScore, &s.Cadence, &s.TypicalAmount, &prev, &s.Currency,
		&s.CardLast4, &s.NextExpectedDate, &s.FirstSeenDate, &s.LastSeenDate, &s.Explanation,
		&s.CreatedAt, &s.UpdatedAt)
	if err != nil {
		return nil, mapErr(err)
	}
	if prev.Valid {
		s.PreviousAmount = &prev.Decimal
	}
	return &s, nil
}

func nullDecimal(d *decimal.Decimal) decimal.NullDecimal {
	if d == nil {
		return decimal.NullDecimal{}
	}
	return decimal.NullDecimal{Decimal: *d, Valid: true}
}

func applyDefaults(s *domain.Subscription) {
	if s.ID == uuid.Nil {
		s.ID = uuid.New()
	}
	if s.State == "" {
		s.State = domain.StatePending
	}
	if s.Currency == "" {
		s.Currency = domain.DefaultCurrency
	}
}

const subInsertCols = `id, user_id, card_id, merchant_id, state, previous_state, title, is_manual, is_trial,
	confidence_score, cadence, typical_amount, previous_amount, currency, card_last4, next_expected_date,
	first_seen_date, last_seen_date, explanation`

func subInsertArgs(s *domain.Subscription) []any {
	return []any{s.ID, s.UserID, s.CardID, s.MerchantID, s.State, s.PreviousState, s.Title, s.IsManual, s.IsTrial,
		s.ConfidenceScore,
		s.Cadence, s.TypicalAmount, nullDecimal(s.PreviousAmount), s.Currency, s.CardLast4,
		s.NextExpectedDate, s.FirstSeenDate, s.LastSeenDate, s.Explanation}
}

func (r *subscriptionRepo) Create(ctx context.Context, s *domain.Subscription) error {
	applyDefaults(s)
	err := r.db.DB(ctx).QueryRow(ctx, `
		INSERT INTO subscriptions (`+subInsertCols+`)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19)
		RETURNING created_at, updated_at`, subInsertArgs(s)...,
	).Scan(&s.CreatedAt, &s.UpdatedAt)
	return mapErr(err)
}

func (r *subscriptionRepo) Upsert(ctx context.Context, s *domain.Subscription) error {
	applyDefaults(s)

	// state и is_manual в DO UPDATE намеренно не трогаем: решения пользователя
	// (rejected / hidden / active) и признак ручного добавления переживают пересчёт.
	// Значения, которые задаёт пользователь (previous_amount, card_last4, explanation),
	// перезаписываются только если детектор передал непустое значение.
	err := r.db.DB(ctx).QueryRow(ctx, `
		INSERT INTO subscriptions (`+subInsertCols+`)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19)
		ON CONFLICT (user_id, merchant_id, cadence) DO UPDATE SET
			card_id            = COALESCE(EXCLUDED.card_id, subscriptions.card_id),
			confidence_score   = EXCLUDED.confidence_score,
			typical_amount     = EXCLUDED.typical_amount,
			previous_amount    = COALESCE(EXCLUDED.previous_amount, subscriptions.previous_amount),
			currency           = EXCLUDED.currency,
			card_last4         = COALESCE(EXCLUDED.card_last4, subscriptions.card_last4),
			is_trial           = CASE WHEN subscriptions.is_manual THEN subscriptions.is_trial ELSE EXCLUDED.is_trial END,
			next_expected_date = EXCLUDED.next_expected_date,
			first_seen_date    = LEAST(subscriptions.first_seen_date, EXCLUDED.first_seen_date),
			last_seen_date     = GREATEST(subscriptions.last_seen_date, EXCLUDED.last_seen_date),
			explanation        = CASE WHEN EXCLUDED.explanation <> '' THEN EXCLUDED.explanation ELSE subscriptions.explanation END,
			updated_at         = now()
		RETURNING id, state, is_manual, first_seen_date, last_seen_date, created_at, updated_at`,
		subInsertArgs(s)...,
	).Scan(&s.ID, &s.State, &s.IsManual, &s.FirstSeenDate, &s.LastSeenDate, &s.CreatedAt, &s.UpdatedAt)
	return mapErr(err)
}

func (r *subscriptionRepo) GetByID(ctx context.Context, userID, id uuid.UUID) (*domain.Subscription, error) {
	return scanSubscription(r.db.DB(ctx).QueryRow(ctx,
		subSelect+` WHERE s.id = $1 AND s.user_id = $2`, id, userID))
}

func (r *subscriptionRepo) List(ctx context.Context, userID uuid.UUID, f domain.SubscriptionFilter) ([]domain.Subscription, error) {
	where := []string{"s.user_id = $1"}
	args := []any{userID}
	add := func(cond string, v any) {
		args = append(args, v)
		where = append(where, fmt.Sprintf(cond, len(args)))
	}
	if len(f.States) > 0 {
		states := make([]string, len(f.States))
		for i, st := range f.States {
			states[i] = string(st)
		}
		add("s.state = ANY($%d)", states)
	}
	if f.Cadence != nil {
		add("s.cadence = $%d", *f.Cadence)
	}
	if f.CardID != nil {
		add("s.card_id = $%d", *f.CardID)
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
		fmt.Sprintf(" ORDER BY s.next_expected_date, s.confidence_score DESC, s.id LIMIT $%d OFFSET $%d",
			len(args)-1, len(args))

	rows, err := r.db.DB(ctx).Query(ctx, q, args...)
	if err != nil {
		return nil, mapErr(err)
	}
	defer rows.Close()

	out := []domain.Subscription{}
	for rows.Next() {
		s, err := scanSubscription(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *s)
	}
	return out, rows.Err()
}

func (r *subscriptionRepo) Update(ctx context.Context, userID, id uuid.UUID, u domain.SubscriptionUpdate) error {
	var amount decimal.NullDecimal
	if u.TypicalAmount != nil {
		amount = decimal.NullDecimal{Decimal: *u.TypicalAmount, Valid: true}
	}
	tag, err := r.db.DB(ctx).Exec(ctx, `
		UPDATE subscriptions SET
			typical_amount     = COALESCE($3, typical_amount),
			previous_amount    = COALESCE($4, previous_amount),
			title              = COALESCE($5, title),
			cadence            = COALESCE($6, cadence),
			next_expected_date = COALESCE($7, next_expected_date),
			card_id            = COALESCE($8, card_id),
			card_last4         = COALESCE($9, card_last4),
			is_trial           = COALESCE($10, is_trial),
			explanation        = COALESCE($11, explanation),
			updated_at         = now()
		WHERE id = $1 AND user_id = $2`,
		id, userID, amount, nullDecimal(u.PreviousAmount), u.Title, u.Cadence, u.NextExpectedDate,
		u.CardID, u.CardLast4, u.IsTrial, u.Explanation)
	if err != nil {
		return mapErr(err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *subscriptionRepo) FindByNormalizedMerchant(ctx context.Context, userID uuid.UUID, normalizedName string, cadence domain.Cadence) (*domain.Subscription, error) {
	return scanSubscription(r.db.DB(ctx).QueryRow(ctx,
		subSelect+` WHERE s.user_id = $1 AND m.normalized_name = $2 AND s.cadence = $3
		 ORDER BY s.created_at, s.id LIMIT 1`, userID, normalizedName, cadence))
}

func (r *subscriptionRepo) ApplyManual(ctx context.Context, userID, id uuid.UUID, m domain.ManualMerge) error {
	tag, err := r.db.DB(ctx).Exec(ctx, `
		UPDATE subscriptions SET
			state              = 'active',
			previous_state     = NULL,
			is_manual          = TRUE,
			confidence_score   = 1,
			title              = COALESCE($3, title),
			typical_amount     = $4,
			previous_amount    = COALESCE($5, previous_amount),
			currency           = $6,
			next_expected_date = $7,
			card_id            = COALESCE($8, card_id),
			card_last4         = COALESCE($9, card_last4),
			is_trial           = $10,
			explanation        = COALESCE($11, explanation),
			first_seen_date    = LEAST(first_seen_date, $12::date),
			last_seen_date     = GREATEST(last_seen_date, $13::date),
			updated_at         = now()
		WHERE id = $1 AND user_id = $2`,
		id, userID, m.Title, m.TypicalAmount, nullDecimal(m.PreviousAmount), m.Currency, m.NextExpectedDate,
		m.CardID, m.CardLast4, m.IsTrial, m.Explanation, m.FirstSeenDate, m.LastSeenDate)
	if err != nil {
		return mapErr(err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *subscriptionRepo) UpdateState(ctx context.Context, userID, id uuid.UUID, from, to domain.State, previous *domain.State) error {
	tag, err := r.db.DB(ctx).Exec(ctx, `
		UPDATE subscriptions SET state = $4, previous_state = $5, updated_at = now()
		WHERE id = $1 AND user_id = $2 AND state = $3`,
		id, userID, from, to, previous)
	if err != nil {
		return mapErr(err)
	}
	if tag.RowsAffected() == 0 {
		// Подписка существовала на момент проверки в usecase, значит её состояние успели изменить параллельно.
		return domain.ErrInvalidTransition
	}
	return nil
}

func (r *subscriptionRepo) Delete(ctx context.Context, userID, id uuid.UUID) error {
	tag, err := r.db.DB(ctx).Exec(ctx, `DELETE FROM subscriptions WHERE id = $1 AND user_id = $2`, id, userID)
	if err != nil {
		return mapErr(err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *subscriptionRepo) ListActiveWithDevices(ctx context.Context) ([]domain.Subscription, error) {
	rows, err := r.db.DB(ctx).Query(ctx, subSelect+`
		WHERE s.state = 'active'
		  AND EXISTS (SELECT 1 FROM device_tokens d WHERE d.user_id = s.user_id AND d.is_active)
		ORDER BY s.user_id, s.next_expected_date, s.id`)
	if err != nil {
		return nil, mapErr(err)
	}
	defer rows.Close()

	var out []domain.Subscription
	for rows.Next() {
		s, err := scanSubscription(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *s)
	}
	return out, rows.Err()
}
