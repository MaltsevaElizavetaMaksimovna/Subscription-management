// Package usecase модуля notifications: регистрация FCM-токенов и настройки push-уведомлений.
package usecase

import (
	"context"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/google/uuid"

	"subscriptions_analyze/internal/notifications/domain"
	"subscriptions_analyze/internal/platform/validation"
)

const maxTokenBytes = 4096 // VARCHAR(4096) в device_tokens

// TxRunner выполняет fn в одной транзакции БД.
type TxRunner interface {
	WithTx(ctx context.Context, fn func(ctx context.Context) error) error
}

// Service - сценарии notifications. userID и sessionID всегда приходят из токена авторизации.
type Service struct {
	Tx       TxRunner
	Tokens   domain.DeviceTokenRepository
	Settings domain.SettingsRepository
}

// cleanToken нормализует и проверяет FCM-токен: непустой, до 4096 байт, без пробелов и управляющих символов.
func cleanToken(raw string) (string, error) {
	t := strings.TrimSpace(raw)
	switch {
	case t == "":
		return "", validation.New("token", "обязательное поле")
	case len(t) > maxTokenBytes || !utf8.ValidString(t):
		return "", validation.New("token", "некорректный токен")
	}
	for _, r := range t {
		if unicode.IsSpace(r) || unicode.IsControl(r) {
			return "", validation.New("token", "некорректный токен")
		}
	}
	return t, nil
}

// RegisterToken регистрирует FCM-токен текущего экземпляра приложения. Идемпотентно. Если у этой сессии был
// другой токен (FCM выдал новый), прежний удаляется; токены сверх MaxTokensPerUser вытесняются.
// Пустая platform означает android.
func (s *Service) RegisterToken(ctx context.Context, userID, sessionID uuid.UUID, token, platform string) error {
	t, err := cleanToken(token)
	if err != nil {
		return err
	}
	p := strings.ToLower(strings.TrimSpace(platform))
	if p == "" {
		p = domain.PlatformAndroid
	}
	if p != domain.PlatformAndroid {
		return validation.New("platform", "допустимое значение: android")
	}
	return s.Tx.WithTx(ctx, func(ctx context.Context) error {
		if err := s.Tokens.Upsert(ctx, userID, t, p, &sessionID); err != nil {
			return err
		}
		if err := s.Tokens.DeleteOthersOfSession(ctx, userID, sessionID, t); err != nil {
			return err
		}
		return s.Tokens.TrimToLimit(ctx, userID, domain.MaxTokensPerUser)
	})
}

// UnregisterToken отвязывает токен от пользователя. Если токен передан - удаляет его (только свой), иначе -
// токены, зарегистрированные из текущей сессии. Идемпотентно: нечего удалять - не ошибка.
func (s *Service) UnregisterToken(ctx context.Context, userID, sessionID uuid.UUID, token *string) error {
	if token != nil && strings.TrimSpace(*token) != "" {
		t, err := cleanToken(*token)
		if err != nil {
			return err
		}
		return s.Tokens.Delete(ctx, userID, t)
	}
	return s.Tokens.DeleteBySession(ctx, userID, sessionID)
}

// GetSettings возвращает настройки пользователя (по умолчанию все типы включены).
func (s *Service) GetSettings(ctx context.Context, userID uuid.UUID) (domain.Settings, error) {
	return s.Settings.Get(ctx, userID)
}

// UpdateSettings полностью заменяет настройки пользователя.
func (s *Service) UpdateSettings(ctx context.Context, userID uuid.UUID, in domain.Settings) (domain.Settings, error) {
	if err := s.Settings.Upsert(ctx, userID, in); err != nil {
		return domain.Settings{}, err
	}
	return in, nil
}
