package repository

import (
	"context"

	"github.com/google/uuid"

	"subscriptions_analyze/internal/entities"
)

type userRepo struct{ db DBTX }

const userCols = `id, auth_type, email, password_hash, external_provider, external_id,
	display_name, avatar_url, avatar_updated_at, created_at, updated_at`

type rowScanner interface{ Scan(dest ...any) error }

func scanUser(r rowScanner) (*entities.User, error) {
	var u entities.User
	err := r.Scan(&u.ID, &u.AuthType, &u.Email, &u.PasswordHash, &u.ExternalProvider,
		&u.ExternalID, &u.DisplayName, &u.AvatarURL, &u.AvatarUpdatedAt, &u.CreatedAt, &u.UpdatedAt)
	if err != nil {
		return nil, mapErr(err)
	}
	return &u, nil
}

func (r *userRepo) Create(ctx context.Context, u *entities.User) error {
	if u.ID == uuid.Nil {
		u.ID = uuid.New()
	}
	err := r.db.QueryRow(ctx, `
		INSERT INTO users (id, auth_type, email, password_hash, external_provider, external_id, display_name)
		VALUES ($1,$2,$3,$4,$5,$6,$7)
		RETURNING created_at, updated_at`,
		u.ID, u.AuthType, u.Email, u.PasswordHash, u.ExternalProvider, u.ExternalID, u.DisplayName,
	).Scan(&u.CreatedAt, &u.UpdatedAt)
	return mapErr(err)
}

func (r *userRepo) GetByID(ctx context.Context, id uuid.UUID) (*entities.User, error) {
	return scanUser(r.db.QueryRow(ctx, `SELECT `+userCols+` FROM users WHERE id = $1`, id))
}

func (r *userRepo) GetByEmail(ctx context.Context, email string) (*entities.User, error) {
	return scanUser(r.db.QueryRow(ctx, `SELECT `+userCols+` FROM users WHERE email = $1`, email))
}

func (r *userRepo) GetByExternal(ctx context.Context, provider, externalID string) (*entities.User, error) {
	return scanUser(r.db.QueryRow(ctx,
		`SELECT `+userCols+` FROM users WHERE external_provider = $1 AND external_id = $2`,
		provider, externalID))
}

func (r *userRepo) UpdateDisplayName(ctx context.Context, id uuid.UUID, name *string) error {
	tag, err := r.db.Exec(ctx,
		`UPDATE users SET display_name = $2, updated_at = now() WHERE id = $1`, id, name)
	if err != nil {
		return mapErr(err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// UpdateAvatar: nil → удалить аватар.
func (r *userRepo) UpdateAvatar(ctx context.Context, id uuid.UUID, avatarURL *string) error {
	tag, err := r.db.Exec(ctx, `
		UPDATE users
		SET avatar_url = $2,
		    avatar_updated_at = CASE WHEN $2::varchar IS NULL THEN NULL ELSE now() END,
		    updated_at = now()
		WHERE id = $1`, id, avatarURL)
	if err != nil {
		return mapErr(err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *userRepo) Delete(ctx context.Context, id uuid.UUID) error {
	tag, err := r.db.Exec(ctx, `DELETE FROM users WHERE id = $1`, id)
	if err != nil {
		return mapErr(err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
