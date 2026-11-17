package httpapi

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"time"

	"github.com/google/uuid"

	"subscriptions_analyze/internal/platform/validation"
	txdomain "subscriptions_analyze/internal/transactions/domain"
	"subscriptions_analyze/internal/transactions/usecase"
)

type txHandlers struct {
	svc *usecase.Service
	log *slog.Logger
}

type txDTO struct {
	ID              uuid.UUID   `json:"id"`
	CardID          uuid.UUID   `json:"card_id"`
	MerchantName    string      `json:"merchant_name"`
	Amount          json.Number `json:"amount"`
	Currency        string      `json:"currency"`
	TransactionDate string      `json:"transaction_date"`
	TransactionType string      `json:"transaction_type"`
	Status          string      `json:"status"`
	Category        *string     `json:"category"`
	IsSynthetic     bool        `json:"is_synthetic"`
	CreatedAt       time.Time   `json:"created_at"`
}

func toTxDTO(t txdomain.Transaction) txDTO {
	return txDTO{ID: t.ID, CardID: t.CardID, MerchantName: t.MerchantName, Amount: json.Number(t.Amount.StringFixed(2)),
		Currency: t.Currency, TransactionDate: t.TransactionDate.Format(dateLayout), TransactionType: string(t.Type),
		Status: string(t.Status), Category: t.Category, IsSynthetic: t.IsSynthetic, CreatedAt: t.CreatedAt}
}

type createTxRequest struct {
	CardID          string      `json:"card_id" validate:"required"`
	MerchantName    string      `json:"merchant_name" validate:"required,max=255"`
	Amount          json.Number `json:"amount" validate:"required"`
	Currency        string      `json:"currency"`
	TransactionDate string      `json:"transaction_date" validate:"required"`
	TransactionType string      `json:"transaction_type"`
	Status          string      `json:"status"`
	Category        *string     `json:"category" validate:"omitempty,max=50"`
}

func (h *txHandlers) fail(w http.ResponseWriter, r *http.Request, err error) {
	HandleError(w, r, h.log, err)
}

func (h *txHandlers) list(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	var v validation.Collector
	f := txdomain.TransactionFilter{}
	if s := q.Get("card_id"); s != "" {
		id, err := uuid.Parse(s)
		if err != nil {
			v.Add("card_id", "некорректный идентификатор")
		}
		f.CardID = &id
	}
	for _, p := range []struct {
		name string
		dst  **time.Time
	}{{"from", &f.From}, {"to", &f.To}} {
		if s := q.Get(p.name); s != "" {
			t, err := time.Parse(dateLayout, s)
			if err != nil {
				v.Add(p.name, "дата в формате ГГГГ-ММ-ДД")
				continue
			}
			*p.dst = &t
		}
	}
	var err error
	if f.Limit, err = queryInt(r, "limit", 50, 1, 200); err != nil {
		v.Add("limit", "целое число от 1 до 200")
	}
	if f.Offset, err = queryInt(r, "offset", 0, 0, 1_000_000); err != nil {
		v.Add("offset", "целое число от 0")
	}
	if err := v.Err(); err != nil {
		h.fail(w, r, err)
		return
	}
	list, err := h.svc.List(r.Context(), principal(r).UserID, f)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	out := make([]txDTO, 0, len(list))
	for _, t := range list {
		out = append(out, toTxDTO(t))
	}
	WriteData(w, r, http.StatusOK, out)
}

func (h *txHandlers) delete(w http.ResponseWriter, r *http.Request) {
	id, err := pathUUID(r, "id", txdomain.ErrNotFound)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	if err := h.svc.Delete(r.Context(), principal(r).UserID, id); err != nil {
		h.fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
