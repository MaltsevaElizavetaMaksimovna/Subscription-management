package httpapi

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"subscriptions_analyze/internal/auth"
	"subscriptions_analyze/internal/auth/domain"
	"subscriptions_analyze/internal/auth/usecase"
	userdomain "subscriptions_analyze/internal/users/domain"
)

// RefreshCookieName — имя cookie с refresh-токеном (префикс __Host- требует Secure, Path=/ и отсутствия Domain).
const RefreshCookieName = "__Host-refresh_token"

type authHandlers struct {
	svc           *usecase.Service
	log           *slog.Logger
	refreshCookie bool
}

// ---- DTO -----------------------------------------------------------------

// userDTO - профиль. display_name, avatar_url и avatar_updated_at присутствуют всегда и могут быть null.
// В avatar_url добавлен параметр ?v=<unix-время avatar_updated_at>, чтобы клиент не держал старую картинку в кэше.
type userDTO struct {
	ID              uuid.UUID  `json:"id" format:"uuid" example:"3f2b8c1e-5a4d-4c0e-9d1a-7b6f2e8a9c10"`
	Email           string     `json:"email" format:"email" example:"maria@example.com"`
	DisplayName     *string    `json:"display_name" extensions:"x-nullable" example:"Мария"`
	AvatarURL       *string    `json:"avatar_url" extensions:"x-nullable" example:"https://cdn.example.com/avatars/3f2b.jpg?v=1764000000"`
	AvatarUpdatedAt *time.Time `json:"avatar_updated_at" format:"date-time" extensions:"x-nullable" example:"2026-11-23T11:00:00Z"`
	CreatedAt       time.Time  `json:"created_at" format:"date-time" example:"2026-11-01T09:30:00Z"`
} // @name User

func toUserDTO(u userdomain.User) userDTO {
	return userDTO{
		ID: u.ID, Email: u.Email, DisplayName: u.DisplayName,
		AvatarURL: versionedAvatarURL(u.AvatarURL, u.AvatarUpdatedAt), AvatarUpdatedAt: u.AvatarUpdatedAt,
		CreatedAt: u.CreatedAt,
	}
}

// versionedAvatarURL дописывает к адресу аватара ?v=<метка времени> (или &v=, если параметры уже есть).
func versionedAvatarURL(url *string, updatedAt *time.Time) *string {
	if url == nil || *url == "" {
		return nil
	}
	if updatedAt == nil {
		return url
	}
	sep := "?"
	if strings.Contains(*url, "?") {
		sep = "&"
	}
	v := *url + sep + "v=" + strconv.FormatInt(updatedAt.Unix(), 10)
	return &v
}

// optionalName отличает «поля нет в JSON» (Set == false) от явного null и от значения.
// Нужен PATCH /users/me: null и пустая строка удаляют имя, а запрос без поля - ошибка.
type optionalName struct {
	Set   bool
	Value *string
}

func (o *optionalName) UnmarshalJSON(b []byte) error {
	o.Set = true
	if string(b) == "null" {
		o.Value = nil
		return nil
	}
	var s string
	if err := json.Unmarshal(b, &s); err != nil {
		var te *json.UnmarshalTypeError
		if errors.As(err, &te) {
			// encoding/json не добавляет имя поля к ошибкам пользовательского UnmarshalJSON -
			// задаём его сами, чтобы клиент получил details.display_name.
			te.Field = "display_name"
		}
		return err
	}
	o.Value = &s
	return nil
}

type updateProfileRequest struct {
	// Поле обязательно: строка до 100 символов (пробелы по краям обрезаются); null или "" удаляют имя.
	DisplayName optionalName `json:"display_name" swaggertype:"string" extensions:"x-nullable" maxLength:"100" example:"Мария"`
} // @name UpdateProfileRequest

type tokensDTO struct {
	AccessToken      string  `json:"access_token" example:"eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."` // короткоживущий JWT для заголовка Authorization: Bearer
	TokenType        string  `json:"token_type" enums:"Bearer" example:"Bearer"`
	ExpiresIn        int     `json:"expires_in" example:"900"`               // время жизни access-токена, секунды
	RefreshToken     string  `json:"refresh_token" example:"q3Zk0d1xW8v..."` // одноразовый refresh-токен (ротируется при каждом /auth/refresh)
	RefreshExpiresIn int     `json:"refresh_expires_in" example:"2592000"`   // время жизни refresh-токена, секунды
	User             userDTO `json:"user"`
} // @name Tokens

type registerRequest struct {
	Email       string  `json:"email" validate:"required,max=254" format:"email" maxLength:"254" example:"maria@example.com"`                 // приводится к нижнему регистру
	Password    string  `json:"password" validate:"required" format:"password" minLength:"8" maxLength:"128" example:"correct-horse-battery"` // 8-128 символов, не из списка распространённых паролей
	DisplayName *string `json:"display_name" validate:"omitempty,max=100" extensions:"x-nullable" maxLength:"100" example:"Мария"`
} // @name RegisterRequest

type loginRequest struct {
	Email    string `json:"email" validate:"required,max=254" format:"email" maxLength:"254" example:"maria@example.com"`
	Password string `json:"password" validate:"required" format:"password" example:"correct-horse-battery"`
} // @name LoginRequest

type refreshRequest struct {
	// Можно не передавать, если включён режим cookie: токен берётся из cookie __Host-refresh_token.
	RefreshToken string `json:"refresh_token" example:"q3Zk0d1xW8v..."`
} // @name RefreshRequest

type changePasswordRequest struct {
	CurrentPassword string `json:"current_password" validate:"required" format:"password" example:"correct-horse-battery"`
	NewPassword     string `json:"new_password" validate:"required" format:"password" minLength:"8" maxLength:"128" example:"new-correct-horse-staple"` // политика как при регистрации
} // @name ChangePasswordRequest

type sessionDTO struct {
	ID         uuid.UUID `json:"id" format:"uuid" example:"9c1d6f0a-2b7e-4a53-8f3c-5e1a7d4b2c68"`
	CreatedAt  time.Time `json:"created_at" format:"date-time" example:"2026-11-20T08:15:00Z"`
	LastUsedAt time.Time `json:"last_used_at" format:"date-time" example:"2026-11-23T10:42:11Z"`
	UserAgent  string    `json:"user_agent" example:"SubsApp/1.4 (Android 14)"`
	IP         string    `json:"ip" example:"203.0.113.7"`
	Current    bool      `json:"current" example:"true"` // true - сессия, из которой сделан этот запрос
} // @name Session

// ---- helpers -------------------------------------------------------------

func (h *authHandlers) meta(r *http.Request) domain.ClientMeta {
	return domain.ClientMeta{UserAgent: r.UserAgent(), IP: ClientIP(r.Context())}
}

func (h *authHandlers) fail(w http.ResponseWriter, r *http.Request, err error) {
	HandleError(w, r, h.log, err)
}

func (h *authHandlers) writeTokens(w http.ResponseWriter, r *http.Request, status int, res *usecase.AuthResult) {
	if h.refreshCookie {
		http.SetCookie(w, &http.Cookie{
			Name: RefreshCookieName, Value: res.RefreshToken, Path: "/", MaxAge: res.RefreshExpiresIn,
			HttpOnly: true, Secure: true, SameSite: http.SameSiteStrictMode,
		})
	}
	WriteData(w, r, status, tokensDTO{
		AccessToken: res.AccessToken, TokenType: "Bearer", ExpiresIn: res.ExpiresIn,
		RefreshToken: res.RefreshToken, RefreshExpiresIn: res.RefreshExpiresIn, User: toUserDTO(res.User),
	})
}

func (h *authHandlers) clearCookie(w http.ResponseWriter) {
	if h.refreshCookie {
		http.SetCookie(w, &http.Cookie{
			Name: RefreshCookieName, Value: "", Path: "/", MaxAge: -1,
			HttpOnly: true, Secure: true, SameSite: http.SameSiteStrictMode,
		})
	}
}

func principal(r *http.Request) auth.Principal {
	p, _ := auth.PrincipalFromContext(r.Context()) // за Require контекст всегда содержит Principal
	return p
}

// ---- handlers ------------------------------------------------------------

// @Summary Регистрация по email и паролю
// @Description Создаёт аккаунт и сразу выдаёт пару токенов (access + refresh).
// @Description Email приводится к нижнему регистру. Пароль: 8-128 символов, слишком распространённые пароли отклоняются.
// @Description Лимит: 5 запросов в час с одного IP.
// @Tags Auth
// @Accept json
// @Produce json
// @Param body body registerRequest true "Данные регистрации"
// @Success 201 {object} successEnvelope{data=tokensDTO}
// @Failure 400 {object} errorEnvelope "VALIDATION_ERROR - некорректный JSON или ошибка валидации; в error.details поле → сообщение"
// @Failure 409 {object} errorEnvelope "EMAIL_TAKEN - email уже зарегистрирован"
// @Failure 429 {object} errorEnvelope "RATE_LIMITED - превышен лимит запросов"
// @Failure 500 {object} errorEnvelope "INTERNAL"
// @Failure 503 {object} errorEnvelope "SERVICE_BUSY - сервис перегружен, повторите через Retry-After секунд"
// @Header 201 {string} Set-Cookie "__Host-refresh_token (HttpOnly; Secure; SameSite=Strict) - только если на сервере включён режим cookie"
// @Header 429 {integer} Retry-After "Секунд до следующей попытки"
// @Header 503 {integer} Retry-After "Секунд до следующей попытки"
// @Router /auth/register [post]
func (h *authHandlers) register(w http.ResponseWriter, r *http.Request) {
	var req registerRequest
	if err := decodeJSON(w, r, &req, false); err != nil {
		h.fail(w, r, err)
		return
	}
	if err := validateStruct(req); err != nil {
		h.fail(w, r, err)
		return
	}
	in := usecase.RegisterInput{Email: req.Email, Password: req.Password, DisplayName: req.DisplayName}
	res, err := h.svc.Register(r.Context(), in, h.meta(r))
	if err != nil {
		h.fail(w, r, err)
		return
	}
	h.writeTokens(w, r, http.StatusCreated, res)
}

// @Summary Вход по email и паролю
// @Description Любая ошибка учётных данных (неизвестный email или неверный пароль) даёт одинаковый ответ INVALID_CREDENTIALS.
// @Description Лимит: 20 запросов за 15 минут с одного IP.
// @Tags Auth
// @Accept json
// @Produce json
// @Param body body loginRequest true "Учётные данные"
// @Success 200 {object} successEnvelope{data=tokensDTO}
// @Failure 400 {object} errorEnvelope "VALIDATION_ERROR - некорректный JSON или ошибка валидации; в error.details поле → сообщение"
// @Failure 401 {object} errorEnvelope "INVALID_CREDENTIALS - неверный email или пароль"
// @Failure 429 {object} errorEnvelope "RATE_LIMITED - превышен лимит запросов"
// @Failure 500 {object} errorEnvelope "INTERNAL"
// @Failure 503 {object} errorEnvelope "SERVICE_BUSY - сервис перегружен, повторите через Retry-After секунд"
// @Header 200 {string} Set-Cookie "__Host-refresh_token (HttpOnly; Secure; SameSite=Strict) - только если на сервере включён режим cookie"
// @Header 429 {integer} Retry-After "Секунд до следующей попытки"
// @Header 503 {integer} Retry-After "Секунд до следующей попытки"
// @Router /auth/login [post]
func (h *authHandlers) login(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if err := decodeJSON(w, r, &req, false); err != nil {
		h.fail(w, r, err)
		return
	}
	if err := validateStruct(req); err != nil {
		h.fail(w, r, err)
		return
	}
	res, err := h.svc.Login(r.Context(), usecase.LoginInput{Email: req.Email, Password: req.Password}, h.meta(r))
	if err != nil {
		h.fail(w, r, err)
		return
	}
	h.writeTokens(w, r, http.StatusOK, res)
}

// @Summary Обновление пары токенов (ротация refresh)
// @Description Принимает refresh-токен в теле запроса либо (в режиме cookie) из cookie __Host-refresh_token, если в теле его нет.
// @Description Refresh-токен одноразовый: в ответе приходит новая пара, старый токен перестаёт работать.
// @Description Повторное использование уже обменянного токена отзывает всю цепочку сессии.
// @Description Лимит: 60 запросов в минуту с одного IP.
// @Tags Auth
// @Accept json
// @Produce json
// @Param body body refreshRequest false "Тело можно не передавать, если токен лежит в cookie"
// @Success 200 {object} successEnvelope{data=tokensDTO}
// @Failure 400 {object} errorEnvelope "VALIDATION_ERROR - некорректный JSON или ошибка валидации; в error.details поле → сообщение"
// @Failure 401 {object} errorEnvelope "INVALID_REFRESH_TOKEN, SESSION_REVOKED, SESSION_EXPIRED"
// @Failure 429 {object} errorEnvelope "RATE_LIMITED - превышен лимит запросов"
// @Failure 500 {object} errorEnvelope "INTERNAL"
// @Header 200 {string} Set-Cookie "__Host-refresh_token (HttpOnly; Secure; SameSite=Strict) - только если на сервере включён режим cookie"
// @Header 429 {integer} Retry-After "Секунд до следующей попытки"
// @Router /auth/refresh [post]
func (h *authHandlers) refresh(w http.ResponseWriter, r *http.Request) {
	var req refreshRequest
	if err := decodeJSON(w, r, &req, true); err != nil {
		h.fail(w, r, err)
		return
	}
	token := req.RefreshToken
	if token == "" && h.refreshCookie { // токен из cookie принимается, если его нет в теле
		if c, err := r.Cookie(RefreshCookieName); err == nil {
			token = c.Value
		}
	}
	res, err := h.svc.Refresh(r.Context(), token, h.meta(r))
	if err != nil {
		h.fail(w, r, err)
		return
	}
	h.writeTokens(w, r, http.StatusOK, res)
}

// @Summary Выход из текущей сессии
// @Description Отзывает текущую сессию (идемпотентно) и очищает cookie с refresh-токеном.
// @Tags Auth
// @Produce json
// @Security BearerAuth
// @Success 204 "Сессия отозвана"
// @Failure 401 {object} errorEnvelope "UNAUTHORIZED, TOKEN_EXPIRED, SESSION_REVOKED"
// @Failure 500 {object} errorEnvelope "INTERNAL"
// @Router /auth/logout [post]
func (h *authHandlers) logout(w http.ResponseWriter, r *http.Request) {
	p := principal(r)
	if err := h.svc.Logout(r.Context(), p.UserID, p.SessionID); err != nil {
		h.fail(w, r, err)
		return
	}
	h.clearCookie(w)
	w.WriteHeader(http.StatusNoContent)
}

// @Summary Выход из всех сессий
// @Description Отзывает все сессии пользователя и очищает cookie с refresh-токеном.
// @Tags Auth
// @Produce json
// @Security BearerAuth
// @Success 204 "Все сессии отозваны"
// @Failure 401 {object} errorEnvelope "UNAUTHORIZED, TOKEN_EXPIRED, SESSION_REVOKED"
// @Failure 500 {object} errorEnvelope "INTERNAL"
// @Router /auth/logout-all [post]
func (h *authHandlers) logoutAll(w http.ResponseWriter, r *http.Request) {
	p := principal(r)
	if err := h.svc.LogoutAll(r.Context(), p.UserID, p.SessionID); err != nil {
		h.fail(w, r, err)
		return
	}
	h.clearCookie(w)
	w.WriteHeader(http.StatusNoContent)
}

// @Summary Профиль текущего пользователя
// @Description Алиас: GET /auth/me.
// @Tags Users
// @Produce json
// @Security BearerAuth
// @Success 200 {object} successEnvelope{data=userDTO}
// @Failure 401 {object} errorEnvelope "UNAUTHORIZED, TOKEN_EXPIRED, SESSION_REVOKED"
// @Failure 500 {object} errorEnvelope "INTERNAL"
// @Router /users/me [get]
func (h *authHandlers) me(w http.ResponseWriter, r *http.Request) {
	u, err := h.svc.Me(r.Context(), principal(r).UserID)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	WriteData(w, r, http.StatusOK, toUserDTO(*u))
}

// PATCH /users/me {"display_name": "Мария"}: до 100 символов, пробелы по краям обрезаются,
// пустая строка или null удаляют имя. Ответ - обновлённый профиль (как GET /users/me).
//
// @Summary Изменить имя профиля
// @Description Поле display_name обязательно: строка до 100 символов (пробелы по краям обрезаются); null или пустая строка удаляют имя.
// @Description Ответ - обновлённый профиль (как GET /users/me).
// @Tags Users
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param body body updateProfileRequest true "Новое имя"
// @Success 200 {object} successEnvelope{data=userDTO}
// @Failure 400 {object} errorEnvelope "VALIDATION_ERROR - некорректный JSON или ошибка валидации; в error.details поле → сообщение"
// @Failure 401 {object} errorEnvelope "UNAUTHORIZED, TOKEN_EXPIRED, SESSION_REVOKED"
// @Failure 500 {object} errorEnvelope "INTERNAL"
// @Router /users/me [patch]
func (h *authHandlers) updateMe(w http.ResponseWriter, r *http.Request) {
	var req updateProfileRequest
	if err := decodeJSON(w, r, &req, false); err != nil {
		h.fail(w, r, err)
		return
	}
	if !req.DisplayName.Set {
		h.fail(w, r, &domain.ValidationError{Fields: map[string]string{
			"display_name": "обязательное поле (null или пустая строка удаляют имя)"}})
		return
	}
	u, err := h.svc.UpdateDisplayName(r.Context(), principal(r).UserID, req.DisplayName.Value)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	WriteData(w, r, http.StatusOK, toUserDTO(*u))
}

// @Summary Список активных сессий
// @Description Сессии пользователя; у той, из которой сделан запрос, current = true.
// @Tags Auth
// @Produce json
// @Security BearerAuth
// @Success 200 {object} successEnvelope{data=[]sessionDTO}
// @Failure 401 {object} errorEnvelope "UNAUTHORIZED, TOKEN_EXPIRED, SESSION_REVOKED"
// @Failure 500 {object} errorEnvelope "INTERNAL"
// @Router /auth/sessions [get]
func (h *authHandlers) sessions(w http.ResponseWriter, r *http.Request) {
	p := principal(r)
	list, err := h.svc.Sessions(r.Context(), p.UserID, p.SessionID)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	out := make([]sessionDTO, 0, len(list))
	for _, s := range list {
		out = append(out, sessionDTO{ID: s.ID, CreatedAt: s.CreatedAt, LastUsedAt: s.LastUsedAt,
			UserAgent: s.UserAgent, IP: s.IP, Current: s.Current})
	}
	WriteData(w, r, http.StatusOK, out)
}

// @Summary Завершить сессию
// @Description Отзывает сессию пользователя по ID. Чужая, несуществующая сессия или некорректный ID - 404.
// @Tags Auth
// @Produce json
// @Security BearerAuth
// @Param id path string true "ID сессии" format(uuid)
// @Success 204 "Сессия отозвана"
// @Failure 401 {object} errorEnvelope "UNAUTHORIZED, TOKEN_EXPIRED, SESSION_REVOKED"
// @Failure 404 {object} errorEnvelope "NOT_FOUND - сессия не найдена"
// @Failure 500 {object} errorEnvelope "INTERNAL"
// @Router /auth/sessions/{id} [delete]
func (h *authHandlers) revokeSession(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		h.fail(w, r, domain.ErrNotFound)
		return
	}
	if err := h.svc.RevokeSession(r.Context(), principal(r).UserID, id); err != nil {
		h.fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// @Summary Смена пароля
// @Description Меняет пароль и отзывает все остальные сессии пользователя (текущая остаётся).
// @Description Неверный текущий пароль возвращается как VALIDATION_ERROR с details.current_password.
// @Tags Auth
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param body body changePasswordRequest true "Текущий и новый пароль"
// @Success 204 "Пароль изменён"
// @Failure 400 {object} errorEnvelope "VALIDATION_ERROR - некорректный JSON или ошибка валидации; в error.details поле → сообщение"
// @Failure 401 {object} errorEnvelope "UNAUTHORIZED, TOKEN_EXPIRED, SESSION_REVOKED"
// @Failure 500 {object} errorEnvelope "INTERNAL"
// @Failure 503 {object} errorEnvelope "SERVICE_BUSY - сервис перегружен, повторите через Retry-After секунд"
// @Header 503 {integer} Retry-After "Секунд до следующей попытки"
// @Router /auth/password/change [post]
func (h *authHandlers) changePassword(w http.ResponseWriter, r *http.Request) {
	var req changePasswordRequest
	if err := decodeJSON(w, r, &req, false); err != nil {
		h.fail(w, r, err)
		return
	}
	if err := validateStruct(req); err != nil {
		h.fail(w, r, err)
		return
	}
	p := principal(r)
	if err := h.svc.ChangePassword(r.Context(), p.UserID, p.SessionID, req.CurrentPassword, req.NewPassword); err != nil {
		h.fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
