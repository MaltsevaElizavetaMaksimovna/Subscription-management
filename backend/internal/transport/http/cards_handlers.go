package httpapi

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/google/uuid"

	carddomain "subscriptions_analyze/internal/cards/domain"
	"subscriptions_analyze/internal/cards/usecase"
)

type cardHandlers struct {
	svc *usecase.Service
	log *slog.Logger
}

type cardDTO struct {
	ID            uuid.UUID  `json:"id" format:"uuid" example:"5d0e7a14-8c3b-4f26-9a1e-2b6c4d8f0e37"`
	CardNumber    string     `json:"card_number" example:"4242"` // последние 4 цифры
	CardType      string     `json:"card_type" enums:"debit,credit,prepaid" example:"debit"`
	PaymentSystem string     `json:"payment_system" enums:"visa,mastercard,mir" example:"mir"`
	BankName      string     `json:"bank_name" example:"Т-Банк"`
	CardName      *string    `json:"card_name" extensions:"x-nullable" example:"Основная"`
	IsDefault     bool       `json:"is_default" example:"true"`    // карта по умолчанию (одна на пользователя)
	IsActive      bool       `json:"is_active" example:"true"`     // false - карта деактивирована
	IsSynthetic   bool       `json:"is_synthetic" example:"false"` // true - создана генератором тестовых данных
	IsLinked      bool       `json:"is_linked" example:"true"`     // false - карта доступна для привязки (GET /cards/available)
	LinkedAt      *time.Time `json:"linked_at" format:"date-time" extensions:"x-nullable" example:"2026-11-02T12:00:00Z"`
	CreatedAt     time.Time  `json:"created_at" format:"date-time" example:"2026-11-01T09:30:00Z"`
} // @name Card

func toCardDTO(c carddomain.Card) cardDTO {
	return cardDTO{ID: c.ID, CardNumber: c.CardNumber, CardType: string(c.CardType), PaymentSystem: string(c.PaymentSystem),
		BankName: c.BankName, CardName: c.CardName, IsDefault: c.IsDefault, IsActive: c.IsActive,
		IsSynthetic: c.IsSynthetic, IsLinked: c.IsLinked, LinkedAt: c.LinkedAt, CreatedAt: c.CreatedAt}
}

func toCardDTOs(cs []carddomain.Card) []cardDTO {
	out := make([]cardDTO, 0, len(cs))
	for _, c := range cs {
		out = append(out, toCardDTO(c))
	}
	return out
}

type createCardRequest struct {
	CardNumber    string  `json:"card_number" validate:"required" pattern:"^[0-9]{4}$" minLength:"4" maxLength:"4" example:"4242"` // ТОЛЬКО последние 4 цифры: полный номер сервис не принимает
	CardType      string  `json:"card_type" enums:"debit,credit,prepaid" default:"debit" example:"debit"`
	PaymentSystem string  `json:"payment_system" enums:"visa,mastercard,mir" default:"mir" example:"visa"`
	BankName      string  `json:"bank_name" validate:"max=100" maxLength:"100" default:"Т-Банк" example:"Сбербанк"`
	CardName      *string `json:"card_name" validate:"omitempty,max=100" extensions:"x-nullable" maxLength:"100" example:"Зарплатная"` // не может быть пустым, если передано
	IsDefault     bool    `json:"is_default" default:"false"`                                                                          // первая активная карта становится картой по умолчанию автоматически
} // @name CreateCardRequest

type updateCardRequest struct {
	CardName *string `json:"card_name" validate:"omitempty,max=100" extensions:"x-nullable" maxLength:"100" example:"Накопительная"`
	CardType *string `json:"card_type" enums:"debit,credit,prepaid" extensions:"x-nullable" example:"credit"`
	IsActive *bool   `json:"is_active" extensions:"x-nullable" example:"true"`
} // @name UpdateCardRequest

func (h *cardHandlers) fail(w http.ResponseWriter, r *http.Request, err error) {
	HandleError(w, r, h.log, err)
}

// @Summary Список привязанных карт
// @Description Возвращает привязанные карты пользователя (is_linked = true). По умолчанию деактивированные карты скрыты.
// @Tags Cards
// @Produce json
// @Security BearerAuth
// @Param include_inactive query bool false "Включить деактивированные карты" default(false)
// @Success 200 {object} successEnvelope{data=[]cardDTO}
// @Failure 401 {object} errorEnvelope "UNAUTHORIZED, TOKEN_EXPIRED, SESSION_REVOKED"
// @Failure 500 {object} errorEnvelope "INTERNAL"
// @Router /cards [get]
func (h *cardHandlers) list(w http.ResponseWriter, r *http.Request) {
	list, err := h.svc.List(r.Context(), principal(r).UserID, r.URL.Query().Get("include_inactive") == "true")
	if err != nil {
		h.fail(w, r, err)
		return
	}
	WriteData(w, r, http.StatusOK, toCardDTOs(list))
}

// available - GET /cards/available: карты, доступные для привязки (is_linked = false).
//
// @Summary Карты, доступные для привязки
// @Description Карты пользователя, которые ещё не привязаны (is_linked = false). Привязать - POST /cards/{id}/link.
// @Tags Cards
// @Produce json
// @Security BearerAuth
// @Success 200 {object} successEnvelope{data=[]cardDTO}
// @Failure 401 {object} errorEnvelope "UNAUTHORIZED, TOKEN_EXPIRED, SESSION_REVOKED"
// @Failure 500 {object} errorEnvelope "INTERNAL"
// @Router /cards/available [get]
func (h *cardHandlers) available(w http.ResponseWriter, r *http.Request) {
	list, err := h.svc.Available(r.Context(), principal(r).UserID)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	WriteData(w, r, http.StatusOK, toCardDTOs(list))
}

type linkCardResponse struct {
	Card      cardDTO          `json:"card"`
	Detection *detectionRunDTO `json:"detection" extensions:"x-nullable"` // null, если поиск не удалось запустить: POST /detection/run
} // @name LinkCardResult

// link - POST /cards/{id}/link: привязывает карту и запускает по ней поиск подписок.
//
// @Summary Привязать карту и запустить поиск подписок
// @Description Привязывает доступную карту. Если у пользователя нет карты по умолчанию, привязанная становится ею.
// @Description После привязки автоматически запускается поиск подписок по карте (без лимита «раз в минуту»).
// @Description Если поиск запустить не удалось, привязка всё равно сохраняется, а detection = null: запустите поиск через POST /detection/run.
// @Tags Cards
// @Produce json
// @Security BearerAuth
// @Param id path string true "ID карты" format(uuid)
// @Success 200 {object} successEnvelope{data=linkCardResponse}
// @Failure 401 {object} errorEnvelope "UNAUTHORIZED, TOKEN_EXPIRED, SESSION_REVOKED"
// @Failure 404 {object} errorEnvelope "CARD_NOT_FOUND - карта не найдена (в том числе чужая или некорректный ID)"
// @Failure 409 {object} errorEnvelope "CONFLICT - конфликт данных, повторите запрос"
// @Failure 500 {object} errorEnvelope "INTERNAL"
// @Router /cards/{id}/link [post]
func (h *cardHandlers) link(w http.ResponseWriter, r *http.Request) {
	id, err := pathUUID(r, "id", carddomain.ErrNotFound)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	res, err := h.svc.Link(r.Context(), principal(r).UserID, id)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	out := linkCardResponse{Card: toCardDTO(*res.Card)}
	if res.Detection != nil {
		d := toDetectionRunDTO(*res.Detection)
		out.Detection = &d
	}
	WriteData(w, r, http.StatusOK, out)
}

// @Summary Добавить карту вручную
// @Description Принимает только последние 4 цифры номера. Карта создаётся привязанной (is_linked = true) и несинтетической.
// @Description Первая активная карта пользователя автоматически становится картой по умолчанию. Лимит - 20 карт на пользователя.
// @Tags Cards
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param body body createCardRequest true "Данные карты"
// @Success 201 {object} successEnvelope{data=cardDTO}
// @Failure 400 {object} errorEnvelope "VALIDATION_ERROR - некорректный JSON или ошибка валидации; в error.details поле → сообщение"
// @Failure 401 {object} errorEnvelope "UNAUTHORIZED, TOKEN_EXPIRED, SESSION_REVOKED"
// @Failure 409 {object} errorEnvelope "CONFLICT - конфликт данных, повторите запрос"
// @Failure 500 {object} errorEnvelope "INTERNAL"
// @Router /cards [post]
func (h *cardHandlers) create(w http.ResponseWriter, r *http.Request) {
	var req createCardRequest
	if err := decodeJSON(w, r, &req, false); err != nil {
		h.fail(w, r, err)
		return
	}
	if err := validateStruct(req); err != nil {
		h.fail(w, r, err)
		return
	}
	c, err := h.svc.Create(r.Context(), principal(r).UserID, usecase.CreateInput{
		CardNumber: req.CardNumber, CardType: carddomain.CardType(req.CardType),
		PaymentSystem: carddomain.PaymentSystem(req.PaymentSystem), BankName: req.BankName,
		CardName: req.CardName, IsDefault: req.IsDefault,
	})
	if err != nil {
		h.fail(w, r, err)
		return
	}
	WriteData(w, r, http.StatusCreated, toCardDTO(*c))
}

// @Summary Получить карту
// @Tags Cards
// @Produce json
// @Security BearerAuth
// @Param id path string true "ID карты" format(uuid)
// @Success 200 {object} successEnvelope{data=cardDTO}
// @Failure 401 {object} errorEnvelope "UNAUTHORIZED, TOKEN_EXPIRED, SESSION_REVOKED"
// @Failure 404 {object} errorEnvelope "CARD_NOT_FOUND - карта не найдена (в том числе чужая или некорректный ID)"
// @Failure 500 {object} errorEnvelope "INTERNAL"
// @Router /cards/{id} [get]
func (h *cardHandlers) get(w http.ResponseWriter, r *http.Request) {
	id, err := pathUUID(r, "id", carddomain.ErrNotFound)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	c, err := h.svc.Get(r.Context(), principal(r).UserID, id)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	WriteData(w, r, http.StatusOK, toCardDTO(*c))
}

// @Summary Изменить карту
// @Description Частичное обновление: можно менять card_name, card_type и is_active. Нужно передать хотя бы одно поле (иначе VALIDATION_ERROR с details.body).
// @Tags Cards
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "ID карты" format(uuid)
// @Param body body updateCardRequest true "Изменяемые поля"
// @Success 200 {object} successEnvelope{data=cardDTO}
// @Failure 400 {object} errorEnvelope "VALIDATION_ERROR - некорректный JSON или ошибка валидации; в error.details поле → сообщение"
// @Failure 401 {object} errorEnvelope "UNAUTHORIZED, TOKEN_EXPIRED, SESSION_REVOKED"
// @Failure 404 {object} errorEnvelope "CARD_NOT_FOUND - карта не найдена (в том числе чужая или некорректный ID)"
// @Failure 409 {object} errorEnvelope "CONFLICT - конфликт данных, повторите запрос"
// @Failure 500 {object} errorEnvelope "INTERNAL"
// @Router /cards/{id} [patch]
func (h *cardHandlers) update(w http.ResponseWriter, r *http.Request) {
	id, err := pathUUID(r, "id", carddomain.ErrNotFound)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	var req updateCardRequest
	if err := decodeJSON(w, r, &req, false); err != nil {
		h.fail(w, r, err)
		return
	}
	if err := validateStruct(req); err != nil {
		h.fail(w, r, err)
		return
	}
	in := usecase.UpdateInput{CardName: req.CardName, IsActive: req.IsActive}
	if req.CardType != nil {
		t := carddomain.CardType(*req.CardType)
		in.CardType = &t
	}
	c, err := h.svc.Update(r.Context(), principal(r).UserID, id, in)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	WriteData(w, r, http.StatusOK, toCardDTO(*c))
}

// @Summary Сделать карту картой по умолчанию
// @Description Подходит только активная привязанная карта; иначе 404 CARD_NOT_FOUND. У прежней карты по умолчанию флаг снимается.
// @Tags Cards
// @Produce json
// @Security BearerAuth
// @Param id path string true "ID карты" format(uuid)
// @Success 200 {object} successEnvelope{data=cardDTO}
// @Failure 401 {object} errorEnvelope "UNAUTHORIZED, TOKEN_EXPIRED, SESSION_REVOKED"
// @Failure 404 {object} errorEnvelope "CARD_NOT_FOUND - карта не найдена (в том числе чужая или некорректный ID)"
// @Failure 409 {object} errorEnvelope "CONFLICT - конфликт данных, повторите запрос"
// @Failure 500 {object} errorEnvelope "INTERNAL"
// @Router /cards/{id}/default [patch]
func (h *cardHandlers) setDefault(w http.ResponseWriter, r *http.Request) {
	id, err := pathUUID(r, "id", carddomain.ErrNotFound)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	c, err := h.svc.SetDefault(r.Context(), principal(r).UserID, id)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	WriteData(w, r, http.StatusOK, toCardDTO(*c))
}

// @Summary Удалить (отвязать) карту
// @Description Деактивирует и отвязывает карту, удаляет все подписки этой карты вместе с историей сумм. Операции (транзакции) карты сохраняются.
// @Description В ответе - число удалённых подписок.
// @Tags Cards
// @Produce json
// @Security BearerAuth
// @Param id path string true "ID карты" format(uuid)
// @Success 200 {object} successEnvelope{data=deleteCardResult}
// @Failure 401 {object} errorEnvelope "UNAUTHORIZED, TOKEN_EXPIRED, SESSION_REVOKED"
// @Failure 404 {object} errorEnvelope "CARD_NOT_FOUND - карта не найдена (в том числе чужая или некорректный ID)"
// @Failure 500 {object} errorEnvelope "INTERNAL"
// @Router /cards/{id} [delete]
func (h *cardHandlers) delete(w http.ResponseWriter, r *http.Request) {
	id, err := pathUUID(r, "id", carddomain.ErrNotFound)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	n, err := h.svc.Delete(r.Context(), principal(r).UserID, id)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	WriteData(w, r, http.StatusOK, map[string]int64{"deleted_subscriptions": n})
}
