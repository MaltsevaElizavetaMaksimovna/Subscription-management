// Package domain модуля users: сущность пользователя и порты доступа к данным.
package domain

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
)

var (
	ErrNotFound = errors.New("users: not found")
	ErrConflict = errors.New("users: conflict")
)

type AuthType string

const (
	AuthTypeGuest AuthType = "guest"
	AuthTypeEmail AuthType = "email"
	AuthTypeOAuth AuthType = "oauth"
)

// User — таблица users. Nullable-поля представлены указателями.
type User struct {
	ID               uuid.UUID  `json:"id"`
	AuthType         AuthType   `json:"auth_type"`
	Email            *string    `json:"email,omitempty"`
	PasswordHash     *string    `json:"-"`
	ExternalProvider *string    `json:"external_provider,omitempty"`
	ExternalID       *string    `json:"external_id,omitempty"`
	DisplayName      *string    `json:"display_name,omitempty"`
	AvatarURL        *string    `json:"avatar_url,omitempty"`
	AvatarUpdatedAt  *time.Time `json:"avatar_updated_at,omitempty"`
	DisabledAt       *time.Time `json:"-"` // не nil — пользователь отключён
	CreatedAt        time.Time  `json:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"`
}

// UserRepository — порт хранилища пользователей.
type UserRepository interface {
	Create(ctx context.Context, u *User) error
	GetByID(ctx context.Context, id uuid.UUID) (*User, error)
	GetByEmail(ctx context.Context, email string) (*User, error)
	GetByExternal(ctx context.Context, provider, externalID string) (*User, error)
	// UpgradeGuest превращает гостя в email-пользователя на месте (тот же id).
	// ErrNotFound — пользователь не найден или не гость; ErrConflict — email занят.
	UpgradeGuest(ctx context.Context, id uuid.UUID, email, passwordHash string, displayName *string) error
	UpdatePasswordHash(ctx context.Context, id uuid.UUID, passwordHash string) error
	UpdateDisplayName(ctx context.Context, id uuid.UUID, name *string) error
	// UpdateAvatar: nil → удалить аватар.
	UpdateAvatar(ctx context.Context, id uuid.UUID, avatarURL *string) error
	Delete(ctx context.Context, id uuid.UUID) error
}
