package domain

import (
	"time"

	"github.com/google/uuid"
)

// Причины отзыва семьи refresh-токенов.
const (
	RevokeLogout         = "logout"
	RevokeLogoutAll      = "logout_all"
	RevokeReuseDetected  = "reuse_detected"
	RevokeLimit          = "limit"
	RevokeUpgrade        = "upgrade"
	RevokePasswordChange = "password_change"
	RevokeUser           = "user_revoked"
)

// Session - одна строка refresh_sessions: один выданный refresh-токен.
// Токен в открытом виде не хранится- только SHA-256 (TokenHash).
type Session struct {
	ID                uuid.UUID
	FamilyID          uuid.UUID // он же sid в access JWT
	UserID            uuid.UUID
	TokenHash         []byte
	ParentID          *uuid.UUID
	UserAgent         string
	IP                string
	FamilyCreatedAt   time.Time
	CreatedAt         time.Time
	UsedAt            *time.Time
	ExpiresAt         time.Time
	AbsoluteExpiresAt time.Time
	RevokedAt         *time.Time
	RevokeReason      string
}

// SessionInfo — активная сессия (семья) для списка пользователя.
type SessionInfo struct {
	ID         uuid.UUID // family_id
	CreatedAt  time.Time
	LastUsedAt time.Time
	UserAgent  string
	IP         string
}

// FamilyRef — ссылка на активную семью (для лимита сессий).
type FamilyRef struct {
	ID        uuid.UUID
	CreatedAt time.Time
}

// ClientMeta — сведения о клиенте, сохраняемые в сессии.
type ClientMeta struct {
	UserAgent string
	IP        string
}

// AccessClaims — проверенные claims access-токена.
type AccessClaims struct {
	UserID    uuid.UUID
	SessionID uuid.UUID
	Guest     bool
	JTI       string
	IssuedAt  time.Time
	ExpiresAt time.Time
}
