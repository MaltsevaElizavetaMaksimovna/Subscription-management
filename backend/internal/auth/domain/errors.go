package domain

import (
	"errors"
	"time"

	"subscriptions_analyze/internal/platform/validation"
)

// Доменные ошибки. В HTTP коды они переводятся в одном месте (transport/http/errors.go)
var (
	ErrUnauthorized        = errors.New("auth: unauthorized")
	ErrTokenExpired        = errors.New("auth: access token expired")
	ErrInvalidCredentials  = errors.New("auth: invalid credentials")
	ErrInvalidRefreshToken = errors.New("auth: invalid refresh token")
	ErrSessionRevoked      = errors.New("auth: session revoked")
	ErrSessionExpired      = errors.New("auth: session expired")
	ErrEmailTaken          = errors.New("auth: email already taken")
	ErrNotFound            = errors.New("auth: not found")
	ErrForbidden           = errors.New("auth: forbidden")
	ErrNotImplemented      = errors.New("auth: not implemented")
)

// Общий тип ошибки входных данных (platform/validation); Fields: поле -> сообщение
type ValidationError = validation.Error

// Создаёт ошибку для одного поля
func NewValidationError(field, msg string) *ValidationError { return validation.New(field, msg) }

// Превышен лимит запросов
type RateLimitedError struct{ RetryAfter time.Duration }

func (e *RateLimitedError) Error() string { return "auth: rate limited" }

// Сервис перегружен
type BusyError struct{ RetryAfter time.Duration }

func (e *BusyError) Error() string { return "auth: service busy" }
