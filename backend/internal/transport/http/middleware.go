package httpapi

import (
	"log/slog"
	"net/http"
	"runtime/debug"
	"strings"
	"time"

	"subscriptions_analyze/internal/auth"
	"subscriptions_analyze/internal/auth/domain"
	"subscriptions_analyze/internal/platform/clock"
)

// Authenticator проверяет Bearer access-токен и список отозванных сессий.
type Authenticator struct {
	Tokens  domain.AccessTokenManager
	Revoked domain.RevokedSIDStore
	Clock   clock.Clock
	Log     *slog.Logger
}

// Authenticate возвращает Principal или доменную ошибку (UNAUTHORIZED / TOKEN_EXPIRED / SESSION_REVOKED).
func (a *Authenticator) Authenticate(r *http.Request) (auth.Principal, error) {
	h := r.Header.Get("Authorization")
	scheme, token, ok := strings.Cut(h, " ")
	if !ok || !strings.EqualFold(scheme, "Bearer") || strings.TrimSpace(token) == "" {
		return auth.Principal{}, domain.ErrUnauthorized
	}
	claims, err := a.Tokens.Parse(strings.TrimSpace(token), a.Clock.Now())
	if err != nil {
		return auth.Principal{}, err
	}
	revoked, err := a.Revoked.IsRevoked(r.Context(), claims.SessionID)
	if err != nil {
		// fail-open: недоступность хранилища отзыва не должна ронять API.
		a.Log.ErrorContext(r.Context(), "revoked sid store unavailable (fail-open)",
			"request_id", RequestIDFrom(r.Context()), "error", err)
	} else if revoked {
		return auth.Principal{}, domain.ErrSessionRevoked
	}
	return auth.Principal{UserID: claims.UserID, SessionID: claims.SessionID, Guest: claims.Guest}, nil
}

// Require — middleware аутентификации: кладёт auth.Principal в контекст запроса.
// Остальные модули получают user_id только отсюда.
func (a *Authenticator) Require(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p, err := a.Authenticate(r)
		if err != nil {
			HandleError(w, r, a.Log, err)
			return
		}
		next.ServeHTTP(w, r.WithContext(auth.ContextWithPrincipal(r.Context(), p)))
	})
}

// RateLimit ограничивает число запросов с одного IP (окно INCR+EXPIRE). Fail-open при ошибке лимитера.
func RateLimit(l domain.RateLimiter, log *slog.Logger, name string, limit int64, window time.Duration) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			key := "auth:rl:" + name + ":" + ClientIP(r.Context())
			n, ttl, err := l.Incr(r.Context(), key, window)
			if err != nil {
				log.ErrorContext(r.Context(), "rate limiter unavailable (fail-open)",
					"request_id", RequestIDFrom(r.Context()), "error", err)
				next.ServeHTTP(w, r)
				return
			}
			if n > limit {
				HandleError(w, r, log, &domain.RateLimitedError{RetryAfter: ttl})
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// NoStore запрещает кеширование ответов (все ответы с токенами).
func NoStore(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Pragma", "no-cache")
		next.ServeHTTP(w, r)
	})
}

// Recoverer превращает панику в INTERNAL и логирует её со стеком.
func Recoverer(log *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				if rec := recover(); rec != nil {
					log.ErrorContext(r.Context(), "panic", "request_id", RequestIDFrom(r.Context()),
						"panic", rec, "stack", string(debug.Stack()))
					WriteError(w, r, http.StatusInternalServerError, "INTERNAL", "Внутренняя ошибка сервера", nil)
				}
			}()
			next.ServeHTTP(w, r)
		})
	}
}

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(code int) {
	w.status = code
	w.ResponseWriter.WriteHeader(code)
}

// AccessLog пишет по строке на запрос. Query-строка и заголовки не логируются (там могут быть токены).
func AccessLog(log *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			sw := &statusWriter{ResponseWriter: w, status: http.StatusOK}
			next.ServeHTTP(sw, r)
			log.InfoContext(r.Context(), "request", "request_id", RequestIDFrom(r.Context()),
				"method", r.Method, "path", r.URL.Path, "status", sw.status,
				"duration_ms", time.Since(start).Milliseconds(), "ip", ClientIP(r.Context()))
		})
	}
}

// UserRateLimit ограничивает число запросов одного аутентифицированного пользователя
// (ключ — user_id из JWT, окно INCR+EXPIRE). Применяется после Authenticator.Require.
// Fail-open при ошибке лимитера.
func UserRateLimit(l domain.RateLimiter, log *slog.Logger, name string, limit int64, window time.Duration) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			p, ok := auth.PrincipalFromContext(r.Context())
			if !ok {
				HandleError(w, r, log, domain.ErrUnauthorized)
				return
			}
			n, ttl, err := l.Incr(r.Context(), "rl:user:"+name+":"+p.UserID.String(), window)
			if err != nil {
				log.ErrorContext(r.Context(), "rate limiter unavailable (fail-open)",
					"request_id", RequestIDFrom(r.Context()), "error", err)
				next.ServeHTTP(w, r)
				return
			}
			if n > limit {
				HandleError(w, r, log, &domain.RateLimitedError{RetryAfter: ttl})
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
