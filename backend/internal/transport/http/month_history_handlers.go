package httpapi

import (
	"net/http"
	"time"

	"github.com/google/uuid"

	"subscriptions_analyze/internal/platform/validation"
	subdomain "subscriptions_analyze/internal/subscriptions/domain"
)

type monthItemDTO struct {
	ID             *string `json:"id" format:"uuid" extensions:"x-nullable" example:"a0b1c2d3-e4f5-4a6b-8c7d-9e0f1a2b3c4d"` // id записи истории; null у overdue
	SubscriptionID string  `json:"subscription_id" format:"uuid" example:"e4b1c2d3-7a8f-4b90-a1c2-3d4e5f6a7b8c"`
	Title          string  `json:"title" example:"Netflix Premium"`
	MerchantIcon   *string `json:"merchant_icon,omitempty" example:"https://cdn.example.com/icons/netflix.png"`
	Kind           string  `json:"kind" enums:"charged,overdue" example:"charged"` // charged - совершённое списание; overdue - ожидаемое, но не поступившее
	Date           string  `json:"date" format:"date" example:"2026-11-03"`
	Amount         float64 `json:"amount" example:"799"`
	Currency       string  `json:"currency" example:"RUB"`
	CardID         *string `json:"card_id" format:"uuid" extensions:"x-nullable" example:"5d0e7a14-8c3b-4f26-9a1e-2b6c4d8f0e37"`
	CardLast4      string  `json:"card_last4" example:"4242"` // пустая строка, если карта неизвестна
} // @name MonthHistoryItem

type monthSummaryDTO struct {
	Currency string  `json:"currency" example:"RUB"`
	Spent    float64 `json:"spent" example:"2398"`   // сумма совершённых списаний (charged)
	Upcoming float64 `json:"upcoming" example:"799"` // ожидаемые списания до конца месяца (для прошедших месяцев - 0)
	Overdue  float64 `json:"overdue" example:"0"`    // сумма просроченных (overdue)
} // @name MonthHistorySummary

type monthHistoryDTO struct {
	Month   string            `json:"month" example:"2026-11"` // ГГГГ-ММ
	Items   []monthItemDTO    `json:"items"`
	Summary []monthSummaryDTO `json:"summary"` // итоги отдельно по каждой валюте
} // @name MonthHistory

func toMonthHistoryDTO(month string, h subdomain.MonthHistory) monthHistoryDTO {
	out := monthHistoryDTO{Month: month, Items: make([]monthItemDTO, 0, len(h.Items)), Summary: make([]monthSummaryDTO, 0, len(h.Summary))}
	for _, it := range h.Items {
		dto := monthItemDTO{
			SubscriptionID: it.SubscriptionID.String(), Title: it.Title, MerchantIcon: it.MerchantIcon,
			Kind: string(it.Kind), Date: it.Date.Format(dateLayout), Amount: money(it.Amount),
			Currency: it.Currency, CardLast4: it.CardLast4,
		}
		if it.HistoryID != nil {
			id := it.HistoryID.String()
			dto.ID = &id
		}
		if it.CardID != nil {
			id := it.CardID.String()
			dto.CardID = &id
		}
		out.Items = append(out.Items, dto)
	}
	for _, s := range h.Summary {
		out.Summary = append(out.Summary, monthSummaryDTO{
			Currency: s.Currency, Spent: money(s.Spent), Upcoming: money(s.Upcoming), Overdue: money(s.Overdue),
		})
	}
	return out
}

// GET /history?month=2026-03&card_id=<uuid>
// Операции активных подписок за месяц: совершённые списания (charged) и просроченные ожидаемые (overdue),
// плюс суммы по валютам. Будущие списания клиент берёт из next_expected_date подписок.
//
// @Summary История списаний за месяц
// @Description Операции активных подписок за месяц для главного экрана: совершённые списания (kind = charged) и просроченные ожидаемые (kind = overdue), плюс итоги по валютам.
// @Description Будущие списания клиент берёт из next_expected_date подписок. Месяц дальше чем на 12 месяцев вперёд от текущего - VALIDATION_ERROR.
// @Tags History
// @Produce json
// @Security BearerAuth
// @Param month query string true "Месяц в формате ГГГГ-ММ, например 2026-11"
// @Param card_id query string false "Только операции этой привязанной карты" format(uuid)
// @Success 200 {object} successEnvelope{data=monthHistoryDTO}
// @Failure 400 {object} errorEnvelope "VALIDATION_ERROR - ошибка валидации; в error.details поле → сообщение"
// @Failure 401 {object} errorEnvelope "UNAUTHORIZED, TOKEN_EXPIRED, SESSION_REVOKED"
// @Failure 404 {object} errorEnvelope "CARD_NOT_FOUND - карта не найдена, чужая или не привязана"
// @Failure 500 {object} errorEnvelope "INTERNAL"
// @Router /history [get]
func (h *subscriptionHandlers) monthHistory(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	raw := q.Get("month")
	if raw == "" {
		h.fail(w, r, validation.New("month", "обязательный параметр, формат ГГГГ-ММ"))
		return
	}
	month, err := time.Parse("2006-01", raw)
	if err != nil {
		h.fail(w, r, validation.New("month", "формат ГГГГ-ММ, например 2026-03"))
		return
	}
	var cardID *uuid.UUID
	if s := q.Get("card_id"); s != "" {
		id, err := uuid.Parse(s)
		if err != nil {
			h.fail(w, r, validation.New("card_id", "некорректный UUID"))
			return
		}
		cardID = &id
	}
	res, err := h.svc.MonthHistory(r.Context(), principal(r).UserID, month, cardID)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	WriteData(w, r, http.StatusOK, toMonthHistoryDTO(month.Format("2006-01"), *res))
}
