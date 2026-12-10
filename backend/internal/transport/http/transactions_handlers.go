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
	ID              uuid.UUID   `json:"id" format:"uuid" example:"c1a8e3f7-6b2d-4d90-b4c5-0e9f1a2b3c4d"`
	CardID          uuid.UUID   `json:"card_id" format:"uuid" example:"5d0e7a14-8c3b-4f26-9a1e-2b6c4d8f0e37"`
	MerchantName    string      `json:"merchant_name" example:"Netflix"`
	Amount          json.Number `json:"amount" swaggertype:"number" example:"799.00"` // всегда с двумя знаками после запятой
	Currency        string      `json:"currency" example:"RUB"`
	TransactionDate string      `json:"transaction_date" format:"date" example:"2026-11-03"`
	TransactionType string      `json:"transaction_type" enums:"DEBIT,CREDIT" example:"DEBIT"` // DEBIT - списание, CREDIT - зачисление
	Status          string      `json:"status" enums:"COMPLETED,FAILED" example:"COMPLETED"`
	Category        *string     `json:"category" extensions:"x-nullable" example:"entertainment"`
	IsSynthetic     bool        `json:"is_synthetic" example:"false"` // true - создана генератором тестовых данных
	CreatedAt       time.Time   `json:"created_at" format:"date-time" example:"2026-11-03T04:00:00Z"`
} // @name Transaction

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

// @Summary Список операций
// @Description Операции пользователя, новые сначала (по дате операции, затем по времени создания).
// @Description Фильтры: карта и период (границы включительно). Если from позже to - VALIDATION_ERROR.
// @Description Пагинация limit/offset; общее число записей не возвращается.
// @Tags Transactions
// @Produce json
// @Security BearerAuth
// @Param card_id query string false "Только операции этой карты" format(uuid)
// @Param from query string false "Начало периода, ГГГГ-ММ-ДД" format(date)
// @Param to query string false "Конец периода, ГГГГ-ММ-ДД" format(date)
// @Param limit query int false "Размер страницы" minimum(1) maximum(200) default(50)
// @Param offset query int false "Смещение" minimum(0) maximum(1000000) default(0)
// @Success 200 {object} successEnvelope{data=[]txDTO}
// @Failure 400 {object} errorEnvelope "VALIDATION_ERROR - ошибка валидации; в error.details поле → сообщение"
// @Failure 401 {object} errorEnvelope "UNAUTHORIZED, TOKEN_EXPIRED, SESSION_REVOKED"
// @Failure 500 {object} errorEnvelope "INTERNAL"
// @Router /transactions [get]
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

// @Summary Удалить операцию
// @Tags Transactions
// @Produce json
// @Security BearerAuth
// @Param id path string true "ID операции" format(uuid)
// @Success 204 "Операция удалена"
// @Failure 401 {object} errorEnvelope "UNAUTHORIZED, TOKEN_EXPIRED, SESSION_REVOKED"
// @Failure 404 {object} errorEnvelope "TRANSACTION_NOT_FOUND - операция не найдена (в том числе чужая или некорректный ID)"
// @Failure 500 {object} errorEnvelope "INTERNAL"
// @Router /transactions/{id} [delete]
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
