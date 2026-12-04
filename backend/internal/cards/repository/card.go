// Package repository (cards) — PostgreSQL-реализация cards/domain.CardRepository.
package repository

import (
	"context"
	"errors"

	"github.com/google/uuid"

	"subscriptions_analyze/internal/cards/domain"
	"subscriptions_analyze/internal/platform/database"
)

type cardRepo struct{ db database.Executor }

// NewCardRepository создаёт репозиторий карт.
func NewCardRepository(db database.Executor) domain.CardRepository { return &cardRepo{db: db} }

func mapErr(err error) error { return database.MapErr(err, domain.ErrNotFound, domain.ErrConflict) }

const cardCols = `id, user_id, card_number, card_type, payment_system, bank_name, card_name,
	is_default, is_active, is_synthetic, is_linked, linked_at, created_at, updated_at`

type rowScanner interface{ Scan(dest ...any) error }

func scanCard(r rowScanner) (*domain.Card, error) {
	var c domain.Card
	err := r.Scan(&c.ID, &c.UserID, &c.CardNumber, &c.CardType, &c.PaymentSystem, &c.BankName,
		&c.CardName, &c.IsDefault, &c.IsActive, &c.IsSynthetic, &c.IsLinked, &c.LinkedAt, &c.CreatedAt, &c.UpdatedAt)
	if err != nil {
		return nil, mapErr(err)
	}
	return &c, nil
}

func (r *cardRepo) Create(ctx context.Context, c *domain.Card) error {
	if c.ID == uuid.Nil {
		c.ID = uuid.New()
	}
	err := r.db.DB(ctx).QueryRow(ctx, `
		INSERT INTO cards
			(id, user_id, card_number, card_type, payment_system, bank_name, card_name,
			 is_default, is_active, is_synthetic, is_linked, linked_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11, CASE WHEN $11 THEN now() END)
		RETURNING linked_at, created_at, updated_at`,
		c.ID, c.UserID, c.CardNumber, c.CardType, c.PaymentSystem, c.BankName, c.CardName,
		c.IsDefault, c.IsActive, c.IsSynthetic, c.IsLinked,
	).Scan(&c.LinkedAt, &c.CreatedAt, &c.UpdatedAt)
	return mapErr(err)
}

func (r *cardRepo) GetByID(ctx context.Context, userID, id uuid.UUID) (*domain.Card, error) {
	return scanCard(r.db.DB(ctx).QueryRow(ctx,
		`SELECT `+cardCols+` FROM cards WHERE id = $1 AND user_id = $2`, id, userID))
}

func (r *cardRepo) ListByUser(ctx context.Context, userID uuid.UUID, onlyActive bool) ([]domain.Card, error) {
	return r.queryCards(ctx, `
		SELECT `+cardCols+` FROM cards
		WHERE user_id = $1 AND (NOT $2 OR is_active)
		ORDER BY is_default DESC, created_at, id`, userID, onlyActive)
}

func (r *cardRepo) queryCards(ctx context.Context, sql string, args ...any) ([]domain.Card, error) {
	rows, err := r.db.DB(ctx).Query(ctx, sql, args...)
	if err != nil {
		return nil, mapErr(err)
	}
	defer rows.Close()

	var out []domain.Card
	for rows.Next() {
		c, err := scanCard(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *c)
	}
	return out, rows.Err()
}

func (r *cardRepo) ListLinked(ctx context.Context, userID uuid.UUID, onlyActive bool) ([]domain.Card, error) {
	return r.queryCards(ctx, `
		SELECT `+cardCols+` FROM cards
		WHERE user_id = $1 AND is_linked AND (NOT $2 OR is_active)
		ORDER BY is_default DESC, created_at, id`, userID, onlyActive)
}

func (r *cardRepo) ListAvailable(ctx context.Context, userID uuid.UUID) ([]domain.Card, error) {
	return r.queryCards(ctx, `
		SELECT `+cardCols+` FROM cards
		WHERE user_id = $1 AND is_synthetic AND NOT is_linked
		ORDER BY created_at, id`, userID)
}

func (r *cardRepo) Link(ctx context.Context, userID, id uuid.UUID) (*domain.Card, error) {
	c, err := scanCard(r.db.DB(ctx).QueryRow(ctx, `
		UPDATE cards SET is_linked = TRUE, is_active = TRUE, linked_at = now(), updated_at = now()
		WHERE id = $1 AND user_id = $2 AND is_synthetic AND NOT is_linked
		RETURNING `+cardCols, id, userID))
	if !errors.Is(err, domain.ErrNotFound) {
		return c, err
	}
	// ни одна строка не подошла: различаем «уже привязана» и «нет такой / недоступна»
	cur, gerr := r.GetByID(ctx, userID, id)
	if gerr != nil {
		return nil, gerr
	}
	if cur.IsLinked {
		return nil, domain.ErrConflict
	}
	return nil, domain.ErrNotFound
}

func (r *cardRepo) DeactivateAndUnlink(ctx context.Context, userID, id uuid.UUID) (int64, error) {
	db := r.db.DB(ctx)
	tag, err := db.Exec(ctx, `
		UPDATE cards SET is_active = FALSE, is_default = FALSE, is_linked = FALSE, linked_at = NULL, updated_at = now()
		WHERE id = $1 AND user_id = $2 AND is_linked`, id, userID)
	if err != nil {
		return 0, mapErr(err)
	}
	if tag.RowsAffected() == 0 {
		return 0, domain.ErrNotFound
	}
	// история сумм удаляется каскадом (ON DELETE CASCADE на subscription_amount_history)
	tag, err = db.Exec(ctx, `DELETE FROM subscriptions WHERE user_id = $1 AND card_id = $2`, userID, id)
	if err != nil {
		return 0, mapErr(err)
	}
	return tag.RowsAffected(), nil
}

func (r *cardRepo) Update(ctx context.Context, userID, id uuid.UUID, u domain.CardUpdate) error {
	tag, err := r.db.DB(ctx).Exec(ctx, `
		UPDATE cards SET
			card_name  = COALESCE($3, card_name),
			card_type  = COALESCE($4, card_type),
			is_active  = COALESCE($5, is_active),
			-- деактивированная карта не может быть картой по умолчанию
			is_default = CASE WHEN $5::boolean IS FALSE THEN FALSE ELSE is_default END,
			updated_at = now()
		WHERE id = $1 AND user_id = $2 AND is_linked`,
		id, userID, u.CardName, u.CardType, u.IsActive)
	if err != nil {
		return mapErr(err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *cardRepo) SetDefault(ctx context.Context, userID, id uuid.UUID) error {
	db := r.db.DB(ctx)
	// Сначала убеждаемся, что карта существует, принадлежит пользователю и активна.
	var ok bool
	if err := db.QueryRow(ctx,
		`SELECT is_active AND is_linked FROM cards WHERE id = $1 AND user_id = $2`, id, userID).Scan(&ok); err != nil {
		return mapErr(err)
	}
	if !ok {
		return domain.ErrNotFound
	}
	// Два оператора (а не один): частичный UNIQUE-индекс не отложенный.
	if _, err := db.Exec(ctx,
		`UPDATE cards SET is_default = FALSE, updated_at = now()
		 WHERE user_id = $1 AND is_default AND id <> $2`, userID, id); err != nil {
		return mapErr(err)
	}
	if _, err := db.Exec(ctx,
		`UPDATE cards SET is_default = TRUE, updated_at = now() WHERE id = $1 AND user_id = $2`,
		id, userID); err != nil {
		return mapErr(err)
	}
	return nil
}

func (r *cardRepo) SoftDelete(ctx context.Context, userID, id uuid.UUID) error {
	tag, err := r.db.DB(ctx).Exec(ctx, `
		UPDATE cards SET is_active = FALSE, is_default = FALSE, updated_at = now()
		WHERE id = $1 AND user_id = $2`, id, userID)
	if err != nil {
		return mapErr(err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *cardRepo) DeleteSyntheticByUser(ctx context.Context, userID uuid.UUID) (int64, error) {
	tag, err := r.db.DB(ctx).Exec(ctx, `
		DELETE FROM cards c
		WHERE c.user_id = $1 AND c.is_synthetic
		  AND NOT EXISTS (SELECT 1 FROM transactions t WHERE t.card_id = c.id)`, userID)
	if err != nil {
		return 0, mapErr(err)
	}
	return tag.RowsAffected(), nil
}
