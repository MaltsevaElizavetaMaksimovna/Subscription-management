package repository

import (
	"context"

	"github.com/google/uuid"

	"subscriptions_analyze/internal/notifications/domain"
	"subscriptions_analyze/internal/platform/database"
)

type deviceTokenRepo struct{ db database.Executor }

// NewDeviceTokenRepository создаёт репозиторий FCM-токенов.
func NewDeviceTokenRepository(db database.Executor) domain.DeviceTokenRepository {
	return &deviceTokenRepo{db: db}
}

func (r *deviceTokenRepo) Upsert(ctx context.Context, userID uuid.UUID, token, platform string, sessionID *uuid.UUID) error {
	_, err := r.db.DB(ctx).Exec(ctx, `
		INSERT INTO device_tokens (user_id, token, platform, session_id, is_active, last_seen_at)
		VALUES ($1, $2, $3, $4, TRUE, now())
		ON CONFLICT (token) DO UPDATE SET
			user_id      = EXCLUDED.user_id,
			platform     = EXCLUDED.platform,
			session_id   = EXCLUDED.session_id,
			is_active    = TRUE,
			updated_at   = now(),
			last_seen_at = now()`,
		userID, token, platform, sessionID)
	return err
}

func (r *deviceTokenRepo) DeleteOthersOfSession(ctx context.Context, userID, sessionID uuid.UUID, keepToken string) error {
	_, err := r.db.DB(ctx).Exec(ctx, `
		DELETE FROM device_tokens WHERE user_id = $1 AND session_id = $2 AND token <> $3`,
		userID, sessionID, keepToken)
	return err
}

func (r *deviceTokenRepo) TrimToLimit(ctx context.Context, userID uuid.UUID, limit int) error {
	_, err := r.db.DB(ctx).Exec(ctx, `
		DELETE FROM device_tokens WHERE id IN (
			SELECT id FROM device_tokens WHERE user_id = $1
			ORDER BY is_active DESC, updated_at DESC, id OFFSET $2)`, userID, limit)
	return err
}

func (r *deviceTokenRepo) Delete(ctx context.Context, userID uuid.UUID, token string) error {
	_, err := r.db.DB(ctx).Exec(ctx, `DELETE FROM device_tokens WHERE user_id = $1 AND token = $2`, userID, token)
	return err
}

func (r *deviceTokenRepo) DeleteBySession(ctx context.Context, userID, sessionID uuid.UUID) error {
	_, err := r.db.DB(ctx).Exec(ctx, `DELETE FROM device_tokens WHERE user_id = $1 AND session_id = $2`, userID, sessionID)
	return err
}

func (r *deviceTokenRepo) ListActive(ctx context.Context, userID uuid.UUID) ([]domain.DeviceToken, error) {
	rows, err := r.db.DB(ctx).Query(ctx, `
		SELECT id, user_id, token, platform, session_id, is_active, created_at, updated_at, last_seen_at
		FROM device_tokens WHERE user_id = $1 AND is_active ORDER BY created_at, id`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []domain.DeviceToken
	for rows.Next() {
		var t domain.DeviceToken
		if err := rows.Scan(&t.ID, &t.UserID, &t.Token, &t.Platform, &t.SessionID, &t.IsActive,
			&t.CreatedAt, &t.UpdatedAt, &t.LastSeenAt); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

func (r *deviceTokenRepo) Deactivate(ctx context.Context, token string) error {
	_, err := r.db.DB(ctx).Exec(ctx, `
		UPDATE device_tokens SET is_active = FALSE, updated_at = now() WHERE token = $1`, token)
	return err
}
