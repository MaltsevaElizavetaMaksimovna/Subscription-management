package httpapi

import (
	"net/http"
	"time"

	"github.com/google/uuid"

	"subscriptions_analyze/internal/platform/validation"
	subdomain "subscriptions_analyze/internal/subscriptions/domain"
)

type monthItemDTO struct {
	ID             *string `json:"id"` // id записи истории; null у overdue
	SubscriptionID string  `json:"subscription_id"`
	Title          string  `json:"title"`
	MerchantIcon   *string `json:"merchant_icon,omitempty"`
	Kind           string  `json:"kind"` // charged | overdue
	Date           string  `json:"date"`
	Amount         float64 `json:"amount"`
	Currency       string  `json:"currency"`
	CardID         *string `json:"card_id"`
	CardLast4      string  `json:"card_last4"`
}

type monthSummaryDTO struct {
	Currency string  `json:"currency"`
	Spent    float64 `json:"spent"`
	Upcoming float64 `json:"upcoming"`
	Overdue  float64 `json:"overdue"`
}

type monthHistoryDTO struct {
	Month   string            `json:"month"`
	Items   []monthItemDTO    `json:"items"`
	Summary []monthSummaryDTO `json:"summary"`
}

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
