package httpapi

import (
	"errors"
	"log/slog"
	"math"
	"net/http"
	"strconv"
	"time"

	"subscriptions_analyze/internal/auth/domain"
	carddomain "subscriptions_analyze/internal/cards/domain"
	subdomain "subscriptions_analyze/internal/subscriptions/domain"
	txdomain "subscriptions_analyze/internal/transactions/domain"
	"subscriptions_analyze/internal/users/avatar"
)

func retryAfterSeconds(d time.Duration) string {
	s := int(math.Ceil(d.Seconds()))
	if s < 1 {
		s = 1
	}
	return strconv.Itoa(s)
}

// HandleError — единственное место перевода ошибок в HTTP-коды.
// Неожиданные ошибки логируются (с request_id) и отдаются как INTERNAL без деталей.
func HandleError(w http.ResponseWriter, r *http.Request, log *slog.Logger, err error) {
	var (
		verr *domain.ValidationError
		rl   *domain.RateLimitedError
		busy *domain.BusyError
	)
	switch {
	case errors.As(err, &verr):
		WriteError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "Ошибка валидации данных", verr.Fields)
	case errors.Is(err, domain.ErrUnauthorized):
		WriteError(w, r, http.StatusUnauthorized, "UNAUTHORIZED", "Требуется авторизация", nil)
	case errors.Is(err, domain.ErrTokenExpired):
		WriteError(w, r, http.StatusUnauthorized, "TOKEN_EXPIRED", "Срок действия токена истёк", nil)
	case errors.Is(err, domain.ErrInvalidCredentials):
		WriteError(w, r, http.StatusUnauthorized, "INVALID_CREDENTIALS", "Неверный email или пароль", nil)
	case errors.Is(err, domain.ErrInvalidRefreshToken):
		WriteError(w, r, http.StatusUnauthorized, "INVALID_REFRESH_TOKEN", "Недействительный refresh-токен", nil)
	case errors.Is(err, domain.ErrSessionRevoked):
		WriteError(w, r, http.StatusUnauthorized, "SESSION_REVOKED", "Сессия отозвана", nil)
	case errors.Is(err, domain.ErrSessionExpired):
		WriteError(w, r, http.StatusUnauthorized, "SESSION_EXPIRED", "Срок действия сессии истёк", nil)
	case errors.Is(err, domain.ErrEmailTaken):
		WriteError(w, r, http.StatusConflict, "EMAIL_TAKEN", "Этот email уже зарегистрирован", nil)
	case errors.As(err, &rl):
		w.Header().Set("Retry-After", retryAfterSeconds(rl.RetryAfter))
		WriteError(w, r, http.StatusTooManyRequests, "RATE_LIMITED", "Слишком много запросов, попробуйте позже", nil)
	case errors.As(err, &busy):
		w.Header().Set("Retry-After", retryAfterSeconds(busy.RetryAfter))
		WriteError(w, r, http.StatusServiceUnavailable, "SERVICE_BUSY", "Сервис временно перегружен, попробуйте позже", nil)
	case errors.Is(err, carddomain.ErrNotFound):
		WriteError(w, r, http.StatusNotFound, "CARD_NOT_FOUND", "Карта не найдена", nil)
	case errors.Is(err, txdomain.ErrNotFound):
		WriteError(w, r, http.StatusNotFound, "TRANSACTION_NOT_FOUND", "Операция не найдена", nil)
	case errors.Is(err, subdomain.ErrNotFound):
		WriteError(w, r, http.StatusNotFound, "SUBSCRIPTION_NOT_FOUND", "Подписка не найдена", nil)
	case errors.Is(err, subdomain.ErrInvalidTransition):
		WriteError(w, r, http.StatusConflict, "INVALID_STATE_TRANSITION",
			"Это действие недоступно для текущего статуса подписки", nil)
	case errors.Is(err, subdomain.ErrConflict):
		WriteError(w, r, http.StatusConflict, "SUBSCRIPTION_EXISTS",
			"Подписка на этот сервис с такой периодичностью уже существует", nil)
	case errors.Is(err, carddomain.ErrConflict), errors.Is(err, txdomain.ErrConflict):
		WriteError(w, r, http.StatusConflict, "CONFLICT", "Конфликт данных, повторите запрос", nil)
	case errors.Is(err, avatar.ErrTooLarge):
		WriteError(w, r, http.StatusRequestEntityTooLarge, "FILE_TOO_LARGE",
			"Файл слишком большой: не более 2 МБ и 25 Мп", nil)
	case errors.Is(err, avatar.ErrUnsupportedType):
		WriteError(w, r, http.StatusUnsupportedMediaType, "UNSUPPORTED_FILE_TYPE",
			"Неподдерживаемый формат файла: допустимы JPEG, PNG и WebP", nil)
	case errors.Is(err, domain.ErrNotFound):
		WriteError(w, r, http.StatusNotFound, "NOT_FOUND", "Не найдено", nil)
	default:
		log.ErrorContext(r.Context(), "internal error",
			"request_id", RequestIDFrom(r.Context()), "method", r.Method, "path", r.URL.Path, "error", err)
		WriteError(w, r, http.StatusInternalServerError, "INTERNAL", "Внутренняя ошибка сервера", nil)
	}
}
