// Package domain модуля notifications: настройки push-уведомлений, FCM-токены устройств и порты хранилищ.
package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
)

// Type - тип push-уведомления (значение data.type в сообщении FCM).
type Type string

const (
	TypePriceIncrease  Type = "price_increase"  // рост цены подписки
	TypeTrialEnding    Type = "trial_ending"    // окончание пробного периода
	TypeMissedCharge   Type = "missed_charge"   // пропущенное списание
	TypeNewFinding     Type = "new_finding"     // новая найденная подписка
	TypeUpcomingCharge Type = "upcoming_charge" // скорое списание
)

// AllTypes - поддерживаемые типы в стабильном порядке.
var AllTypes = []Type{TypePriceIncrease, TypeTrialEnding, TypeMissedCharge, TypeNewFinding, TypeUpcomingCharge}

func (t Type) Valid() bool {
	for _, x := range AllTypes {
		if t == x {
			return true
		}
	}
	return false
}

// Settings - какие типы уведомлений включены. Применяются ко всем устройствам пользователя.
type Settings struct {
	PriceIncrease  bool
	TrialEnding    bool
	MissedCharge   bool
	NewFinding     bool
	UpcomingCharge bool
}

// DefaultSettings - все типы включены (так же, как «нет строки» в notification_settings).
func DefaultSettings() Settings {
	return Settings{PriceIncrease: true, TrialEnding: true, MissedCharge: true, NewFinding: true, UpcomingCharge: true}
}

// Enabled сообщает, разрешён ли тип. Неизвестный тип считается выключенным: такой push не отправляем.
func (s Settings) Enabled(t Type) bool {
	switch t {
	case TypePriceIncrease:
		return s.PriceIncrease
	case TypeTrialEnding:
		return s.TrialEnding
	case TypeMissedCharge:
		return s.MissedCharge
	case TypeNewFinding:
		return s.NewFinding
	case TypeUpcomingCharge:
		return s.UpcomingCharge
	}
	return false
}

// PlatformAndroid - единственная поддерживаемая платформа.
const PlatformAndroid = "android"

// DeviceToken - FCM-токен экземпляра приложения (адрес доставки, не идентификатор устройства).
type DeviceToken struct {
	ID         uuid.UUID
	UserID     uuid.UUID
	Token      string
	Platform   string
	SessionID  *uuid.UUID
	IsActive   bool
	CreatedAt  time.Time
	UpdatedAt  time.Time
	LastSeenAt *time.Time
}

// MaxTokensPerUser - предел токенов на пользователя; лишние (самые давно обновлявшиеся) удаляются.
const MaxTokensPerUser = 20

// SettingsRepository - порт хранилища настроек. Все операции ограничены userID.
type SettingsRepository interface {
	// Get возвращает настройки; если строки нет - DefaultSettings().
	Get(ctx context.Context, userID uuid.UUID) (Settings, error)
	Upsert(ctx context.Context, userID uuid.UUID, s Settings) error
}

// DeviceTokenRepository - порт хранилища FCM-токенов.
type DeviceTokenRepository interface {
	// Upsert регистрирует токен идемпотентно (ключ - сам токен): повтор не создаёт дубликат, токен
	// активируется, а при смене владельца переходит к userID. Вызывайте в одной транзакции с
	// DeleteOthersOfSession и TrimToLimit.
	Upsert(ctx context.Context, userID uuid.UUID, token, platform string, sessionID *uuid.UUID) error
	// DeleteOthersOfSession удаляет остальные токены пользователя из той же сессии (экземпляр приложения
	// получил новый токен - прежний недействителен).
	DeleteOthersOfSession(ctx context.Context, userID, sessionID uuid.UUID, keepToken string) error
	// TrimToLimit оставляет у пользователя не более limit токенов (удаляет давно обновлявшиеся).
	TrimToLimit(ctx context.Context, userID uuid.UUID, limit int) error
	// Delete отвязывает токен от пользователя; чужой или неизвестный токен не затрагивается.
	Delete(ctx context.Context, userID uuid.UUID, token string) error
	// DeleteBySession отвязывает токены пользователя, зарегистрированные из этой сессии.
	DeleteBySession(ctx context.Context, userID, sessionID uuid.UUID) error
	// ListActive - активные токены пользователя (для отправки push).
	ListActive(ctx context.Context, userID uuid.UUID) ([]DeviceToken, error)
	// Deactivate помечает токен недействительным (FCM сообщил UNREGISTERED/INVALID_ARGUMENT).
	Deactivate(ctx context.Context, token string) error
}
