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
	ID            uuid.UUID  `json:"id"`
	CardNumber    string     `json:"card_number"` // последние 4 цифры
	CardType      string     `json:"card_type"`
	PaymentSystem string     `json:"payment_system"`
	BankName      string     `json:"bank_name"`
	CardName      *string    `json:"card_name"`
	IsDefault     bool       `json:"is_default"`
	IsActive      bool       `json:"is_active"`
	IsSynthetic   bool       `json:"is_synthetic"`
	IsLinked      bool       `json:"is_linked"`
	LinkedAt      *time.Time `json:"linked_at"`
	CreatedAt     time.Time  `json:"created_at"`
}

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
	CardNumber    string  `json:"card_number" validate:"required"`
	CardType      string  `json:"card_type"`
	PaymentSystem string  `json:"payment_system"`
	BankName      string  `json:"bank_name" validate:"max=100"`
	CardName      *string `json:"card_name" validate:"omitempty,max=100"`
	IsDefault     bool    `json:"is_default"`
}

type updateCardRequest struct {
	CardName *string `json:"card_name" validate:"omitempty,max=100"`
	CardType *string `json:"card_type"`
	IsActive *bool   `json:"is_active"`
}

func (h *cardHandlers) fail(w http.ResponseWriter, r *http.Request, err error) {
	HandleError(w, r, h.log, err)
}

func (h *cardHandlers) list(w http.ResponseWriter, r *http.Request) {
	list, err := h.svc.List(r.Context(), principal(r).UserID, r.URL.Query().Get("include_inactive") == "true")
	if err != nil {
		h.fail(w, r, err)
		return
	}
	WriteData(w, r, http.StatusOK, toCardDTOs(list))
}

// available - GET /cards/available: карты, доступные для привязки (is_linked = false).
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
	Detection *detectionRunDTO `json:"detection"` // null, если поиск не удалось запустить: POST /detection/run
}

// link - POST /cards/{id}/link: привязывает карту и запускает по ней поиск подписок.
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
