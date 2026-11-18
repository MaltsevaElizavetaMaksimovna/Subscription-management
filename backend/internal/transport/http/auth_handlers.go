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
	ID              uuid.UUID  `json:"id"`
	Email           string     `json:"email"`
	DisplayName     *string    `json:"display_name"`
	AvatarURL       *string    `json:"avatar_url"`
	AvatarUpdatedAt *time.Time `json:"avatar_updated_at"`
	CreatedAt       time.Time  `json:"created_at"`
}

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
	DisplayName optionalName `json:"display_name"`
}

type tokensDTO struct {
	AccessToken      string  `json:"access_token"`
	TokenType        string  `json:"token_type"`
	ExpiresIn        int     `json:"expires_in"`
	RefreshToken     string  `json:"refresh_token"`
	RefreshExpiresIn int     `json:"refresh_expires_in"`
	User             userDTO `json:"user"`
}

type registerRequest struct {
	Email       string  `json:"email" validate:"required,max=254"`
	Password    string  `json:"password" validate:"required"`
	DisplayName *string `json:"display_name" validate:"omitempty,max=100"`
}

type loginRequest struct {
	Email    string `json:"email" validate:"required,max=254"`
	Password string `json:"password" validate:"required"`
}

type refreshRequest struct {
	RefreshToken string `json:"refresh_token"`
}

type changePasswordRequest struct {
	CurrentPassword string `json:"current_password" validate:"required"`
	NewPassword     string `json:"new_password" validate:"required"`
}

type sessionDTO struct {
	ID         uuid.UUID `json:"id"`
	CreatedAt  time.Time `json:"created_at"`
	LastUsedAt time.Time `json:"last_used_at"`
	UserAgent  string    `json:"user_agent"`
	IP         string    `json:"ip"`
	Current    bool      `json:"current"`
}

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

func (h *authHandlers) logout(w http.ResponseWriter, r *http.Request) {
	p := principal(r)
	if err := h.svc.Logout(r.Context(), p.UserID, p.SessionID); err != nil {
		h.fail(w, r, err)
		return
	}
	h.clearCookie(w)
	w.WriteHeader(http.StatusNoContent)
}

func (h *authHandlers) logoutAll(w http.ResponseWriter, r *http.Request) {
	p := principal(r)
	if err := h.svc.LogoutAll(r.Context(), p.UserID, p.SessionID); err != nil {
		h.fail(w, r, err)
		return
	}
	h.clearCookie(w)
	w.WriteHeader(http.StatusNoContent)
}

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
