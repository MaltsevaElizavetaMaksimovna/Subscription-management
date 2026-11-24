// Package repository (notifications) - PostgreSQL-реализации портов notifications/domain.
package repository

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"subscriptions_analyze/internal/notifications/domain"
	"subscriptions_analyze/internal/platform/database"
)

type settingsRepo struct{ db database.Executor }

// NewSettingsRepository создаёт репозиторий настроек уведомлений.
func NewSettingsRepository(db database.Executor) domain.SettingsRepository {
	return &settingsRepo{db: db}
}

func (r *settingsRepo) Get(ctx context.Context, userID uuid.UUID) (domain.Settings, error) {
	var s domain.Settings
	err := r.db.DB(ctx).QueryRow(ctx, `
		SELECT price_increase, trial_ending, missed_charge, new_finding, upcoming_charge
		FROM notification_settings WHERE user_id = $1`, userID).
		Scan(&s.PriceIncrease, &s.TrialEnding, &s.MissedCharge, &s.NewFinding, &s.UpcomingCharge)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.DefaultSettings(), nil
	}
	return s, err
}

func (r *settingsRepo) Upsert(ctx context.Context, userID uuid.UUID, s domain.Settings) error {
	_, err := r.db.DB(ctx).Exec(ctx, `
		INSERT INTO notification_settings
			(user_id, price_increase, trial_ending, missed_charge, new_finding, upcoming_charge, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, now())
		ON CONFLICT (user_id) DO UPDATE SET
			price_increase  = EXCLUDED.price_increase,
			trial_ending    = EXCLUDED.trial_ending,
			missed_charge   = EXCLUDED.missed_charge,
			new_finding     = EXCLUDED.new_finding,
			upcoming_charge = EXCLUDED.upcoming_charge,
			updated_at      = now()`,
		userID, s.PriceIncrease, s.TrialEnding, s.MissedCharge, s.NewFinding, s.UpcomingCharge)
	return err
}
