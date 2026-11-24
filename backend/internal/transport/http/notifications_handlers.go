package httpapi

import (
	"log/slog"
	"net/http"

	notifdomain "subscriptions_analyze/internal/notifications/domain"
	notifuse "subscriptions_analyze/internal/notifications/usecase"
)

type notificationHandlers struct {
	svc *notifuse.Service
	log *slog.Logger
}

func (h *notificationHandlers) fail(w http.ResponseWriter, r *http.Request, err error) {
	HandleError(w, r, h.log, err)
}

// ---- FCM-токены ------------------------------------------------------------

type pushTokenRequest struct {
	Token    string `json:"token" validate:"required,max=4096"`
	Platform string `json:"platform" validate:"omitempty,max=20"` // android (по умолчанию)
}

// putToken - PUT /devices/push-token: регистрирует FCM-токен текущего экземпляра приложения (идемпотентно).
func (h *notificationHandlers) putToken(w http.ResponseWriter, r *http.Request) {
	var req pushTokenRequest
	if err := decodeJSON(w, r, &req, false); err != nil {
		h.fail(w, r, err)
		return
	}
	if err := validateStruct(req); err != nil {
		h.fail(w, r, err)
		return
	}
	p := principal(r)
	if err := h.svc.RegisterToken(r.Context(), p.UserID, p.SessionID, req.Token, req.Platform); err != nil {
		h.fail(w, r, err)
		return
	}
	WriteData(w, r, http.StatusOK, map[string]bool{"registered": true})
}

type deleteTokenRequest struct {
	Token *string `json:"token" validate:"omitempty,max=4096"`
}

// deleteToken - DELETE /devices/push-token. Токен можно передать в теле {"token": ...} или в query ?token=;
// без него отвязываются токены, зарегистрированные из текущей сессии (клиенту не нужно хранить токен).
func (h *notificationHandlers) deleteToken(w http.ResponseWriter, r *http.Request) {
	var req deleteTokenRequest
	if err := decodeJSON(w, r, &req, true); err != nil {
		h.fail(w, r, err)
		return
	}
	if err := validateStruct(req); err != nil {
		h.fail(w, r, err)
		return
	}
	token := req.Token
	if q := r.URL.Query().Get("token"); token == nil && q != "" {
		token = &q
	}
	p := principal(r)
	if err := h.svc.UnregisterToken(r.Context(), p.UserID, p.SessionID, token); err != nil {
		h.fail(w, r, err)
		return
	}
	WriteData(w, r, http.StatusOK, map[string]bool{"deleted": true})
}

// ---- настройки -------------------------------------------------------------

// settingsDTO - объект settings. В запросе все поля обязательны (указатели отличают «нет поля» от false).
type settingsRequest struct {
	PriceIncrease  *bool `json:"price_increase" validate:"required"`
	TrialEnding    *bool `json:"trial_ending" validate:"required"`
	MissedCharge   *bool `json:"missed_charge" validate:"required"`
	NewFinding     *bool `json:"new_finding" validate:"required"`
	UpcomingCharge *bool `json:"upcoming_charge" validate:"required"`
}

type settingsDTO struct {
	PriceIncrease  bool `json:"price_increase"`
	TrialEnding    bool `json:"trial_ending"`
	MissedCharge   bool `json:"missed_charge"`
	NewFinding     bool `json:"new_finding"`
	UpcomingCharge bool `json:"upcoming_charge"`
}

func toSettingsDTO(s notifdomain.Settings) settingsDTO {
	return settingsDTO{s.PriceIncrease, s.TrialEnding, s.MissedCharge, s.NewFinding, s.UpcomingCharge}
}

func (h *notificationHandlers) getSettings(w http.ResponseWriter, r *http.Request) {
	s, err := h.svc.GetSettings(r.Context(), principal(r).UserID)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	WriteData(w, r, http.StatusOK, toSettingsDTO(s))
}

func (h *notificationHandlers) putSettings(w http.ResponseWriter, r *http.Request) {
	var req settingsRequest
	if err := decodeJSON(w, r, &req, false); err != nil {
		h.fail(w, r, err)
		return
	}
	if err := validateStruct(req); err != nil {
		h.fail(w, r, err)
		return
	}
	s, err := h.svc.UpdateSettings(r.Context(), principal(r).UserID, notifdomain.Settings{
		PriceIncrease: *req.PriceIncrease, TrialEnding: *req.TrialEnding, MissedCharge: *req.MissedCharge,
		NewFinding: *req.NewFinding, UpcomingCharge: *req.UpcomingCharge,
	})
	if err != nil {
		h.fail(w, r, err)
		return
	}
	WriteData(w, r, http.StatusOK, toSettingsDTO(s))
}
