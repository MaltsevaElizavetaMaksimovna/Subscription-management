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
	Token    string `json:"token" validate:"required,max=4096" maxLength:"4096" example:"fcm-registration-token"`
	Platform string `json:"platform" validate:"omitempty,max=20" enums:"android" default:"android" example:"android"` // сейчас поддерживается только android
} // @name PushTokenRequest

// putToken - PUT /devices/push-token: регистрирует FCM-токен текущего экземпляра приложения (идемпотентно).
//
// @Summary Зарегистрировать FCM-токен устройства
// @Description Регистрирует FCM-токен текущего экземпляра приложения; привязывается к текущей сессии. Идемпотентно.
// @Description Поддерживаемая платформа: android (по умолчанию).
// @Tags Devices
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param body body pushTokenRequest true "FCM-токен"
// @Success 200 {object} successEnvelope{data=pushTokenRegistered}
// @Failure 400 {object} errorEnvelope "VALIDATION_ERROR - некорректный JSON или ошибка валидации; в error.details поле → сообщение"
// @Failure 401 {object} errorEnvelope "UNAUTHORIZED, TOKEN_EXPIRED, SESSION_REVOKED"
// @Failure 500 {object} errorEnvelope "INTERNAL"
// @Router /devices/push-token [put]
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
	Token *string `json:"token" validate:"omitempty,max=4096" extensions:"x-nullable" maxLength:"4096" example:"fcm-registration-token"`
} // @name DeletePushTokenRequest

// deleteToken - DELETE /devices/push-token. Токен можно передать в теле {"token": ...} или в query ?token=;
// без него отвязываются токены, зарегистрированные из текущей сессии (клиенту не нужно хранить токен).
//
// @Summary Отвязать FCM-токен устройства
// @Description Токен можно передать в теле запроса {"token": ...} или в query ?token=. Без токена отвязываются все токены, зарегистрированные из текущей сессии (клиенту не нужно хранить токен).
// @Tags Devices
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param token query string false "FCM-токен (альтернатива полю token в теле)"
// @Param body body deleteTokenRequest false "Необязательное тело с токеном"
// @Success 200 {object} successEnvelope{data=pushTokenDeleted}
// @Failure 400 {object} errorEnvelope "VALIDATION_ERROR - некорректный JSON или ошибка валидации; в error.details поле → сообщение"
// @Failure 401 {object} errorEnvelope "UNAUTHORIZED, TOKEN_EXPIRED, SESSION_REVOKED"
// @Failure 500 {object} errorEnvelope "INTERNAL"
// @Router /devices/push-token [delete]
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
	PriceIncrease  *bool `json:"price_increase" validate:"required" example:"true"`   // рост цены подписки
	TrialEnding    *bool `json:"trial_ending" validate:"required" example:"true"`     // окончание пробного периода
	MissedCharge   *bool `json:"missed_charge" validate:"required" example:"true"`    // пропущенное списание
	NewFinding     *bool `json:"new_finding" validate:"required" example:"true"`      // новая найденная подписка
	UpcomingCharge *bool `json:"upcoming_charge" validate:"required" example:"false"` // скорое списание
} // @name NotificationSettingsRequest

type settingsDTO struct {
	PriceIncrease  bool `json:"price_increase" example:"true"`   // рост цены подписки
	TrialEnding    bool `json:"trial_ending" example:"true"`     // окончание пробного периода
	MissedCharge   bool `json:"missed_charge" example:"true"`    // пропущенное списание
	NewFinding     bool `json:"new_finding" example:"true"`      // новая найденная подписка
	UpcomingCharge bool `json:"upcoming_charge" example:"false"` // скорое списание
} // @name NotificationSettings

func toSettingsDTO(s notifdomain.Settings) settingsDTO {
	return settingsDTO{s.PriceIncrease, s.TrialEnding, s.MissedCharge, s.NewFinding, s.UpcomingCharge}
}

// @Summary Настройки push-уведомлений
// @Description Какие типы уведомлений включены. Пока настройки не сохранялись, все типы включены.
// @Tags Notifications
// @Produce json
// @Security BearerAuth
// @Success 200 {object} successEnvelope{data=settingsDTO}
// @Failure 401 {object} errorEnvelope "UNAUTHORIZED, TOKEN_EXPIRED, SESSION_REVOKED"
// @Failure 500 {object} errorEnvelope "INTERNAL"
// @Router /notifications/settings [get]
func (h *notificationHandlers) getSettings(w http.ResponseWriter, r *http.Request) {
	s, err := h.svc.GetSettings(r.Context(), principal(r).UserID)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	WriteData(w, r, http.StatusOK, toSettingsDTO(s))
}

// @Summary Сохранить настройки push-уведомлений
// @Description Полная замена настроек: все пять полей обязательны (отсутствующее поле - VALIDATION_ERROR, а не false).
// @Tags Notifications
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param body body settingsRequest true "Настройки"
// @Success 200 {object} successEnvelope{data=settingsDTO}
// @Failure 400 {object} errorEnvelope "VALIDATION_ERROR - некорректный JSON или ошибка валидации; в error.details поле → сообщение"
// @Failure 401 {object} errorEnvelope "UNAUTHORIZED, TOKEN_EXPIRED, SESSION_REVOKED"
// @Failure 500 {object} errorEnvelope "INTERNAL"
// @Router /notifications/settings [put]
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
