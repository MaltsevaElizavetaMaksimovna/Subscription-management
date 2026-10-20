package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
)

// TxRunner выполняет fn в одной транзакции БД
type TxRunner interface {
	WithTx(ctx context.Context, fn func(ctx context.Context) error) error
}

// SessionRepository - порт хранилища refresh-сессий
type SessionRepository interface {
	// LockUser берёт транзакционную advisory-блокировку пользователя: сериализует выдачу сессий
	// (лимит семей). Вызывать внутри TxRunner.WithTx.
	LockUser(ctx context.Context, userID uuid.UUID) error
	Create(ctx context.Context, s *Session) error
	// GetByHashForUpdate - SELECT ... FOR UPDATE по хешу токена; ErrNotFound, если нет
	GetByHashForUpdate(ctx context.Context, tokenHash []byte) (*Session, error)
	// MarkUsed помечает токен использованным; ErrNotFound, если он уже использован
	MarkUsed(ctx context.Context, id uuid.UUID, at time.Time) error
	// ActiveFamilies - живые семьи пользователя, от старой к новой
	ActiveFamilies(ctx context.Context, userID uuid.UUID, now time.Time) ([]FamilyRef, error)
	ListActive(ctx context.Context, userID uuid.UUID, now time.Time) ([]SessionInfo, error)
	// RevokeFamily отзывает семью целиком; возвращает число отозванных строк
	RevokeFamily(ctx context.Context, familyID uuid.UUID, reason string, at time.Time) (int64, error)
	// RevokeUserFamily отзывает семью пользователя; ErrNotFound - семья чужая/не существует/уже отозвана
	RevokeUserFamily(ctx context.Context, userID, familyID uuid.UUID, reason string, at time.Time) error
	// RevokeAllByUser отзывает все семьи (кроме except, если задан); возвращает их family_id
	RevokeAllByUser(ctx context.Context, userID uuid.UUID, except *uuid.UUID, reason string, at time.Time) ([]uuid.UUID, error)
	// TryCleanupLock берёт xact-блокировку фоновой очистки (pg_try_advisory_xact_lock)
	TryCleanupLock(ctx context.Context) (bool, error)
	// DeleteExpired удаляет строки с expires_at < before
	DeleteExpired(ctx context.Context, before time.Time) (int64, error)
}

// PasswordHasher - хеширование паролей (Argon2id).
type PasswordHasher interface {
	Hash(ctx context.Context, password string) (string, error)
	// Verify сравнивает пароль с PHC-строкой; needsRehash - параметры хеша слабее текущих.
	Verify(ctx context.Context, password, encoded string) (ok, needsRehash bool, err error)
	// VerifyDummy выполняет проверку против фиктивного хеша (выравнивание времени для неизвестного email).
	VerifyDummy(ctx context.Context, password string) error
}

// AccessTokenManager - выпуск и проверка access JWT.
type AccessTokenManager interface {
	Issue(userID, sid uuid.UUID, guest bool, now time.Time) (string, AccessClaims, error)
	// Parse возвращает ErrTokenExpired или ErrUnauthorized.
	Parse(token string, now time.Time) (*AccessClaims, error)
}

// RevokedSIDStore - список мгновенно отозванных sid (в целевой схеме - Redis auth:revoked_sid:{sid}).
type RevokedSIDStore interface {
	Revoke(ctx context.Context, sid uuid.UUID, ttl time.Duration) error
	IsRevoked(ctx context.Context, sid uuid.UUID) (bool, error)
}

// RateLimiter - счётчики с окном «INCR + EXPIRE»
type RateLimiter interface {
	// Incr увеличивает счётчик ключа; первое обращение запускает окно window.
	Incr(ctx context.Context, key string, window time.Duration) (count int64, ttl time.Duration, err error)
	// Count возвращает текущее значение без изменения (0, если ключа нет).
	Count(ctx context.Context, key string) (count int64, ttl time.Duration, err error)
	Reset(ctx context.Context, key string) error
}

// Mailer - отправка писем (сброс пароля вне объёма; интерфейс оставлен под будущие сценарии).
type Mailer interface {
	Send(ctx context.Context, to, subject, body string) error
}
