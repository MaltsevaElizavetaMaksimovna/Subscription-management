// Package repository (users) — PostgreSQL-реализация users/domain.UserRepository.
package repository

import (
	"context"

	"github.com/google/uuid"

	"subscriptions_analyze/internal/platform/database"
	"subscriptions_analyze/internal/users/domain"
)

type userRepo struct{ db database.Executor }

// NewUserRepository создаёт репозиторий пользователей.
func NewUserRepository(db database.Executor) domain.UserRepository { return &userRepo{db: db} }

const userCols = `id, auth_type, email, password_hash, external_provider, external_id,
	display_name, avatar_url, avatar_updated_at, disabled_at, created_at, updated_at`

type rowScanner interface{ Scan(dest ...any) error }

func mapErr(err error) error { return database.MapErr(err, domain.ErrNotFound, domain.ErrConflict) }

func scanUser(r rowScanner) (*domain.User, error) {
	var u domain.User
	err := r.Scan(&u.ID, &u.AuthType, &u.Email, &u.PasswordHash, &u.ExternalProvider,
		&u.ExternalID, &u.DisplayName, &u.AvatarURL, &u.AvatarUpdatedAt, &u.DisabledAt, &u.CreatedAt, &u.UpdatedAt)
	if err != nil {
		return nil, mapErr(err)
	}
	return &u, nil
}

func (r *userRepo) Create(ctx context.Context, u *domain.User) error {
	if u.ID == uuid.Nil {
		u.ID = uuid.New()
	}
	err := r.db.DB(ctx).QueryRow(ctx, `
		INSERT INTO users (id, auth_type, email, password_hash, external_provider, external_id, display_name)
		VALUES ($1,$2,$3,$4,$5,$6,$7)
		RETURNING created_at, updated_at`,
		u.ID, u.AuthType, u.Email, u.PasswordHash, u.ExternalProvider, u.ExternalID, u.DisplayName,
	).Scan(&u.CreatedAt, &u.UpdatedAt)
	return mapErr(err)
}

func (r *userRepo) GetByID(ctx context.Context, id uuid.UUID) (*domain.User, error) {
	return scanUser(r.db.DB(ctx).QueryRow(ctx, `SELECT `+userCols+` FROM users WHERE id = $1`, id))
}

func (r *userRepo) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
	return scanUser(r.db.DB(ctx).QueryRow(ctx, `SELECT `+userCols+` FROM users WHERE email = $1`, email))
}

func (r *userRepo) GetByExternal(ctx context.Context, provider, externalID string) (*domain.User, error) {
	return scanUser(r.db.DB(ctx).QueryRow(ctx,
		`SELECT `+userCols+` FROM users WHERE external_provider = $1 AND external_id = $2`,
		provider, externalID))
}

func (r *userRepo) UpgradeGuest(ctx context.Context, id uuid.UUID, email, passwordHash string, displayName *string) error {
	tag, err := r.db.DB(ctx).Exec(ctx, `
		UPDATE users
		SET auth_type = 'email', email = $2, password_hash = $3,
		    display_name = COALESCE($4, display_name), updated_at = now()
		WHERE id = $1 AND auth_type = 'guest'`, id, email, passwordHash, displayName)
	if err != nil {
		return mapErr(err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *userRepo) UpdatePasswordHash(ctx context.Context, id uuid.UUID, passwordHash string) error {
	tag, err := r.db.DB(ctx).Exec(ctx,
		`UPDATE users SET password_hash = $2, updated_at = now() WHERE id = $1`, id, passwordHash)
	if err != nil {
		return mapErr(err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *userRepo) UpdateDisplayName(ctx context.Context, id uuid.UUID, name *string) error {
	tag, err := r.db.DB(ctx).Exec(ctx,
		`UPDATE users SET display_name = $2, updated_at = now() WHERE id = $1`, id, name)
	if err != nil {
		return mapErr(err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *userRepo) UpdateAvatar(ctx context.Context, id uuid.UUID, avatarURL *string) error {
	tag, err := r.db.DB(ctx).Exec(ctx, `
		UPDATE users
		SET avatar_url = $2,
		    avatar_updated_at = CASE WHEN $2::varchar IS NULL THEN NULL ELSE now() END,
		    updated_at = now()
		WHERE id = $1`, id, avatarURL)
	if err != nil {
		return mapErr(err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *userRepo) Delete(ctx context.Context, id uuid.UUID) error {
	tag, err := r.db.DB(ctx).Exec(ctx, `DELETE FROM users WHERE id = $1`, id)
	if err != nil {
		return mapErr(err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}
