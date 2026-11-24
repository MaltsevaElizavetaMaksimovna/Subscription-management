package repository

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"subscriptions_analyze/internal/notifications/domain"
	"subscriptions_analyze/internal/platform/database"
)

type deliveryRepo struct{ db database.Executor }

// NewDeliveryRepository создаёт репозиторий журнала доставки (notification_deliveries).
func NewDeliveryRepository(db database.Executor) domain.DeliveryRepository {
	return &deliveryRepo{db: db}
}

func (r *deliveryRepo) Claim(ctx context.Context, d domain.NewDelivery) (uuid.UUID, bool, error) {
	var id uuid.UUID
	err := r.db.DB(ctx).QueryRow(ctx, `
		INSERT INTO notification_deliveries (id, user_id, subscription_id, type, dedup_key, status, attempts, created_at)
		VALUES ($1, $2, $3, $4, $5, 'pending', 1, $6)
		ON CONFLICT (user_id, dedup_key) DO UPDATE
			SET status = 'pending', attempts = notification_deliveries.attempts + 1
			WHERE notification_deliveries.status = 'failed' AND notification_deliveries.attempts < $7
		RETURNING id`,
		uuid.New(), d.UserID, d.SubscriptionID, string(d.Type), d.DedupKey, d.At, d.MaxAttempts).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return uuid.Nil, false, nil // уже обработано, обрабатывается или исчерпало попытки
	}
	if err != nil {
		return uuid.Nil, false, err
	}
	return id, true, nil
}

func (r *deliveryRepo) Finish(ctx context.Context, id uuid.UUID, status domain.DeliveryStatus, at time.Time) error {
	_, err := r.db.DB(ctx).Exec(ctx, `
		UPDATE notification_deliveries
		SET status = $2::text, sent_at = CASE WHEN $2::text = 'sent' THEN $3::timestamptz ELSE sent_at END
		WHERE id = $1`, id, string(status), at)
	return err
}

func (r *deliveryRepo) DeleteOlderThan(ctx context.Context, before time.Time) (int64, error) {
	tag, err := r.db.DB(ctx).Exec(ctx, `DELETE FROM notification_deliveries WHERE created_at < $1`, before)
	if err != nil {
		return 0, err
	}
	return tag.RowsAffected(), nil
}
