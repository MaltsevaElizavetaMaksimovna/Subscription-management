package httpapi

import (
	"log/slog"
	"net/http"
	"net/netip"
	"time"

	"github.com/go-chi/chi/v5"

	_ "subscriptions_analyze/docs"
	"subscriptions_analyze/internal/auth/domain"
	"subscriptions_analyze/internal/auth/usecase"
	carduse "subscriptions_analyze/internal/cards/usecase"
	datagenerator "subscriptions_analyze/internal/core/data_generator"
	detuse "subscriptions_analyze/internal/detection/usecase"
	notifuse "subscriptions_analyze/internal/notifications/usecase"
	subdomain "subscriptions_analyze/internal/subscriptions/domain"
	subuse "subscriptions_analyze/internal/subscriptions/usecase"
	txuse "subscriptions_analyze/internal/transactions/usecase"
	"subscriptions_analyze/internal/users/avatar"

	httpSwagger "github.com/swaggo/http-swagger"
)

// Limit — не более Max запросов за Window на IP
type Limit struct {
	Max    int64
	Window time.Duration
}

// RateLimits — лимиты по IP для публичных эндпоинтов auth.
type RateLimits struct {
	Register, Login, Refresh Limit
	// Synthetic — генерация синтетических данных, на пользователя (user_id из JWT).
	Synthetic Limit
	// Avatar - загрузка аватара, на пользователя: перекодирование изображения заметно нагружает CPU.
	Avatar Limit
}

// DefaultRateLimits — значения из ТЗ.
func DefaultRateLimits() RateLimits {
	return RateLimits{
		Register: Limit{5, time.Hour},
		Login:    Limit{20, 15 * time.Minute},
		Refresh:  Limit{60, time.Minute},
		// 10 генераций в час на пользователя.
		Synthetic: Limit{10, time.Hour},
		Avatar:    Limit{20, time.Hour},
	}
}

// Deps — зависимости HTTP-слоя.
type Deps struct {
	Auth          *usecase.Service
	Cards         *carduse.Service
	Transactions  *txuse.Service
	Subscriptions *subuse.Service
	Generator     *datagenerator.Service
	Detection     *detuse.Service
	Notifications *notifuse.Service
	Avatars       *avatar.Service
	// Media - раздача файлов локального хранилища аватаров (только режим разработки); nil - не монтируется.
	Media          http.Handler
	Authn          *Authenticator
	Limiter        domain.RateLimiter
	Log            *slog.Logger
	TrustedProxies []netip.Prefix
	Limits         RateLimits
	RefreshCookie  bool
}

// NewRouter собирает chi-роутер. Базовый путь API — /api/v1.
func NewRouter(d Deps) http.Handler {
	h := &authHandlers{svc: d.Auth, log: d.Log, refreshCookie: d.RefreshCookie}
	cards := &cardHandlers{svc: d.Cards, log: d.Log}
	txs := &txHandlers{svc: d.Transactions, log: d.Log}
	subs := &subscriptionHandlers{svc: d.Subscriptions, log: d.Log}
	syn := &syntheticHandlers{svc: d.Generator, log: d.Log}
	det := &detectionHandlers{svc: d.Detection, log: d.Log}
	notif := &notificationHandlers{svc: d.Notifications, log: d.Log}
	avatars := &avatarHandlers{svc: d.Avatars, log: d.Log}
	avatarRL := UserRateLimit(d.Limiter, d.Log, "avatar", d.Limits.Avatar.Max, d.Limits.Avatar.Window)
	userRL := UserRateLimit(d.Limiter, d.Log, "synthetic", d.Limits.Synthetic.Max, d.Limits.Synthetic.Window)
	rl := func(name string, l Limit) func(http.Handler) http.Handler {
		return RateLimit(d.Limiter, d.Log, name, l.Max, l.Window)
	}

	r := chi.NewRouter()
	r.Use(RequestID, RealIP(d.TrustedProxies), Recoverer(d.Log), AccessLog(d.Log))
	r.NotFound(func(w http.ResponseWriter, r *http.Request) {
		WriteError(w, r, http.StatusNotFound, "NOT_FOUND", "Не найдено", nil)
	})
	r.MethodNotAllowed(func(w http.ResponseWriter, r *http.Request) {
		WriteError(w, r, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "Метод не поддерживается", nil)
	})

	r.Get("/swagger/*", httpSwagger.Handler(
		httpSwagger.URL("/swagger/doc.json"),
	))

	mountMedia(r, d.Media)

	r.Route("/api/v1", func(r chi.Router) {
		r.Route("/auth", func(r chi.Router) {
			r.Use(NoStore)

			// Публичные
			r.With(rl("register", d.Limits.Register)).Post("/register", h.register)
			r.With(rl("login", d.Limits.Login)).Post("/login", h.login)
			r.With(rl("refresh", d.Limits.Refresh)).Post("/refresh", h.refresh)

			// Требуют bearer
			r.Group(func(r chi.Router) {
				r.Use(d.Authn.Require)
				r.Post("/logout", h.logout)
				r.Post("/logout-all", h.logoutAll)
				r.Get("/me", h.me)
				r.Get("/sessions", h.sessions)
				r.Delete("/sessions/{id}", h.revokeSession)
				r.Post("/password/change", h.changePassword)
			})
		})

		// Остальные эндпоинты: только Bearer; user_id берётся исключительно из токена.
		r.Group(func(r chi.Router) {
			r.Use(d.Authn.Require)

			// Профиль: GET /users/me - то же, что GET /auth/me.
			r.Route("/users", func(r chi.Router) {
				r.Use(NoStore)
				r.Get("/me", h.me)
				r.Patch("/me", h.updateMe)
				r.With(avatarRL).Put("/me/avatar", avatars.put)
				r.Delete("/me/avatar", avatars.remove)
			})

			r.Route("/cards", func(r chi.Router) {
				r.Get("/", cards.list)
				r.Post("/", cards.create)
				r.Get("/available", cards.available)
				r.Get("/{id}", cards.get)
				r.Patch("/{id}", cards.update)
				r.Delete("/{id}", cards.delete)
				r.Patch("/{id}/default", cards.setDefault)
				r.Post("/{id}/link", cards.link)
			})

			r.Get("/history", subs.monthHistory)

			r.Route("/subscriptions", func(r chi.Router) {
				r.Get("/", subs.list)
				r.Post("/", subs.create)
				r.Get("/with-history", subs.listWithHistory) // статический путь приоритетнее /{id}
				r.Get("/{id}", subs.get)
				r.Patch("/{id}", subs.update)
				r.Delete("/{id}", subs.delete)
				r.Post("/{id}/confirm", subs.action(subdomain.ActionConfirm))
				r.Post("/{id}/hide", subs.action(subdomain.ActionHide))
				r.Post("/{id}/reject", subs.action(subdomain.ActionReject))
				r.Post("/{id}/restore", subs.action(subdomain.ActionRestore))
				r.Post("/{id}/state", subs.state)
				r.Get("/{id}/history", subs.history)
				r.Get("/{id}/transactions", subs.transactions)
			})

			// Push-уведомления: токены устройств и настройки
			r.Route("/devices", func(r chi.Router) {
				r.Use(NoStore)
				r.Put("/push-token", notif.putToken)
				r.Delete("/push-token", notif.deleteToken)
			})
			r.Route("/notifications", func(r chi.Router) {
				r.Use(NoStore)
				r.Get("/settings", notif.getSettings)
				r.Put("/settings", notif.putSettings)
			})

			r.Route("/detection", func(r chi.Router) {
				r.Use(NoStore)
				r.Post("/run", det.run)
				r.Get("/status", det.status)
			})

			r.Route("/transactions", func(r chi.Router) {
				r.Get("/", txs.list)
				r.Delete("/{id}", txs.delete)
			})

			r.Route("/synthetic", func(r chi.Router) {
				r.Get("/scenarios", syn.scenarios)
				r.Delete("/reset", syn.reset)
				r.With(userRL).Post("/generate-cards", syn.generateCards)
				r.With(userRL).Post("/generate-history", syn.generateHistory)
				r.With(userRL).Post("/generate-subscription", syn.generateSubscription)
			})
		})
	})
	return r
}

// mountMedia подключает раздачу файлов локального хранилища аватаров на /media (nil - ничего не делает).
// Публичный путь без авторизации: файлы - это уже опубликованные аватары с непредсказуемыми именами.
func mountMedia(r chi.Router, media http.Handler) {
	if media != nil {
		r.Mount("/media", http.StripPrefix("/media", media))
	}
}
