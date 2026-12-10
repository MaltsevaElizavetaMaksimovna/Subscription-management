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

// User - таблица users. Вход только по email и паролю, поэтому Email и PasswordHash обязательны.
// Остальные nullable-поля представлены указателями.
type User struct {
	ID              uuid.UUID  `json:"id"`
	Email           string     `json:"email"`
	PasswordHash    string     `json:"-"`
	DisplayName     *string    `json:"display_name,omitempty"`
	AvatarURL       *string    `json:"avatar_url,omitempty"`
	AvatarUpdatedAt *time.Time `json:"avatar_updated_at,omitempty"`
	DisabledAt      *time.Time `json:"-"` // не nil - пользователь отключён
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

// UserRepository - порт хранилища пользователей.
type UserRepository interface {
	Create(ctx context.Context, u *User) error
	GetByID(ctx context.Context, id uuid.UUID) (*User, error)
	GetByEmail(ctx context.Context, email string) (*User, error)
	UpdatePasswordHash(ctx context.Context, id uuid.UUID, passwordHash string) error
	UpdateDisplayName(ctx context.Context, id uuid.UUID, name *string) error
	// UpdateAvatar: nil -> удалить аватар.
	UpdateAvatar(ctx context.Context, id uuid.UUID, avatarURL *string) error
	// SwapAvatar атомарно заменяет avatar_url (nil - удалить) и возвращает прежний адрес (nil, если его не было).
	// Прежний адрес читается под блокировкой строки: при параллельных загрузках каждый объект удаляется ровно один раз.
	SwapAvatar(ctx context.Context, id uuid.UUID, avatarURL *string) (previous *string, err error)
	Delete(ctx context.Context, id uuid.UUID) error
}
