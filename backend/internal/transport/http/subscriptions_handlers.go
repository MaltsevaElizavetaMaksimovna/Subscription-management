package httpapi

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"subscriptions_analyze/internal/platform/validation"
	subdomain "subscriptions_analyze/internal/subscriptions/domain"
	"subscriptions_analyze/internal/subscriptions/usecase"
)

type subscriptionHandlers struct {
	svc *usecase.Service
	log *slog.Logger
}

func (h *subscriptionHandlers) fail(w http.ResponseWriter, r *http.Request, err error) {
	HandleError(w, r, h.log, err)
}

// ---- DTO ------------------------------------------------------------------

// subscriptionDTO — контракт ответа для мобильного клиента (data.* внутри общего конверта).
// Даты — строки YYYY-MM-DD (LocalDate), суммы — числа с точностью до копеек.
// Status — вычисляемый (paid | upcoming | trial | skipped); State — решение пользователя
// (active | hidden | rejected | pending); IsManual — подписка добавлена вручную.
type subscriptionDTO struct {
	ID     string `json:"id"`
	UserID string `json:"user_id"`

	MerchantName string  `json:"merchant_name"`
	MerchantIcon *string `json:"merchant_icon,omitempty"`
	// Title — название для показа: заданное пользователем, иначе равно merchant_name; не пустое.
	Title string `json:"title"`

	Status string  `json:"status"`
	Amount float64 `json:"amount"`

	PreviousAmount *float64 `json:"previous_amount,omitempty"`
	Currency       string   `json:"currency"`
	Cadence        string   `json:"cadence"`

	ConfidenceScore float64 `json:"confidence_score"`

	NextExpectedDate string `json:"next_expected_date"`
	FirstSeenDate    string `json:"first_seen_date"`
	LastSeenDate     string `json:"last_seen_date"`

	CardLast4 string `json:"card_last4"`
	IsTrial   bool   `json:"is_trial"`

	Explanation string `json:"explanation"`

	State string `json:"state"`
	// PreviousState — состояние до hide/reject (active | pending); null у остальных.
	PreviousState *string `json:"previous_state"`
	IsManual      bool    `json:"is_manual"`
}

func money(d decimal.Decimal) float64 { return d.Round(2).InexactFloat64() }

func toSubscriptionDTO(it usecase.Item) subscriptionDTO {
	var prev *float64
	if it.PreviousAmount != nil {
		p := money(*it.PreviousAmount)
		prev = &p
	}
	last4 := ""
	if it.CardLast4 != nil {
		last4 = *it.CardLast4
	}
	var prevState *string
	if it.PreviousState != nil {
		ps := string(*it.PreviousState)
		prevState = &ps
	}
	return subscriptionDTO{
		ID: it.ID.String(), UserID: it.UserID.String(),
		MerchantName: it.MerchantName, MerchantIcon: it.MerchantIcon, Title: it.DisplayTitle(),
		Status: string(it.Status), Amount: money(it.TypicalAmount),
		PreviousAmount: prev, Currency: it.Currency, Cadence: string(it.Cadence),
		ConfidenceScore:  it.ConfidenceScore.Round(3).InexactFloat64(),
		NextExpectedDate: it.NextExpectedDate.Format(dateLayout),
		FirstSeenDate:    it.FirstSeenDate.Format(dateLayout),
		LastSeenDate:     it.LastSeenDate.Format(dateLayout),
		CardLast4:        last4, IsTrial: it.IsTrial, Explanation: it.Explanation,
		State: string(it.State), PreviousState: prevState, IsManual: it.IsManual,
	}
}

func toSubscriptionDTOs(items []usecase.Item) []subscriptionDTO {
	out := make([]subscriptionDTO, 0, len(items))
	for _, it := range items {
		out = append(out, toSubscriptionDTO(it))
	}
	return out
}

type historyDTO struct {
	ID             uuid.UUID  `json:"id"`
	SubscriptionID uuid.UUID  `json:"subscription_id"`
	TransactionID  *uuid.UUID `json:"transaction_id,omitempty"`
	CardID         *uuid.UUID `json:"card_id,omitempty"`
	Amount         float64    `json:"amount"`
	Currency       string     `json:"currency"`
	ChargedAt      string     `json:"charged_at"`
	Source         string     `json:"source"`
}

func toHistoryDTOs(hs []subdomain.AmountHistory) []historyDTO {
	out := make([]historyDTO, 0, len(hs))
	for _, h := range hs {
		out = append(out, historyDTO{
			ID: h.ID, SubscriptionID: h.SubscriptionID, TransactionID: h.TransactionID, CardID: h.CardID,
			Amount: money(h.Amount), Currency: h.Currency, ChargedAt: h.ChargedAt.Format(dateLayout),
			Source: string(h.Source),
		})
	}
	return out
}

type subscriptionWithHistoryDTO struct {
	subscriptionDTO
	History []historyDTO `json:"history"`
}

// ---- запросы --------------------------------------------------------------

type createSubscriptionRequest struct {
	MerchantName     string       `json:"merchant_name" validate:"required,max=255"`
	Title            *string      `json:"title" validate:"omitempty,max=255"`
	Amount           json.Number  `json:"amount" validate:"required"`
	PreviousAmount   *json.Number `json:"previous_amount"`
	Currency         string       `json:"currency" validate:"max=3"`
	Cadence          string       `json:"cadence" validate:"required"`
	NextExpectedDate string       `json:"next_expected_date" validate:"required"`
	FirstSeenDate    *string      `json:"first_seen_date"`
	LastSeenDate     *string      `json:"last_seen_date"`
	CardID           *string      `json:"card_id"`
	CardLast4        *string      `json:"card_last4" validate:"omitempty,max=4"`
	IsTrial          bool         `json:"is_trial"`
	Explanation      string       `json:"explanation" validate:"max=1000"`
	State            string       `json:"state"`
}

// updateSubscriptionRequest — PATCH /subscriptions/{id}: все поля необязательны, нужно хотя бы одно.
// Статус меняется только действиями /confirm, /hide, /reject, /restore.
type updateSubscriptionRequest struct {
	Title            *string      `json:"title" validate:"omitempty,max=255"`
	Amount           *json.Number `json:"amount"`
	Cadence          *string      `json:"cadence"`
	NextExpectedDate *string      `json:"next_expected_date"`
	CardID           *string      `json:"card_id"`
	IsTrial          *bool        `json:"is_trial"`
	Explanation      *string      `json:"explanation" validate:"omitempty,max=1000"`
}

func parseDecimal(field string, n json.Number) (decimal.Decimal, error) {
	d, err := decimal.NewFromString(n.String())
	if err != nil {
		return decimal.Zero, validation.New(field, "некорректное число")
	}
	return d, nil
}

func parseOptDecimal(field string, n *json.Number) (*decimal.Decimal, error) {
	if n == nil {
		return nil, nil
	}
	d, err := parseDecimal(field, *n)
	if err != nil {
		return nil, err
	}
	return &d, nil
}

// parseStates разбирает state=active или список state=active,pending (без повторов, порядок сохраняется).
func parseStates(s string) ([]subdomain.State, error) {
	var out []subdomain.State
	seen := map[subdomain.State]bool{}
	for _, part := range strings.Split(s, ",") {
		st := subdomain.State(strings.TrimSpace(part))
		if !st.Valid() {
			return nil, validation.New("state", "допустимые значения: active, hidden, rejected, pending (через запятую)")
		}
		if !seen[st] {
			seen[st] = true
			out = append(out, st)
		}
	}
	return out, nil
}

func parseListFilter(r *http.Request) (subdomain.SubscriptionFilter, error) {
	q := r.URL.Query()
	var f subdomain.SubscriptionFilter
	if s := q.Get("state"); s != "" {
		states, err := parseStates(s)
		if err != nil {
			return f, err
		}
		f.States = states
	}
	if s := q.Get("cadence"); s != "" {
		c := subdomain.Cadence(s)
		if !c.Valid() {
			return f, validation.New("cadence", "допустимые значения: weekly, monthly, yearly")
		}
		f.Cadence = &c
	}
	if s := q.Get("card_id"); s != "" {
		id, err := parseOptUUID("card_id", &s)
		if err != nil {
			return f, err
		}
		f.CardID = id
	}
	if s := q.Get("min_confidence"); s != "" {
		d, err := decimal.NewFromString(s)
		if err != nil || d.IsNegative() || d.GreaterThan(decimal.NewFromInt(1)) {
			return f, validation.New("min_confidence", "число от 0 до 1")
		}
		f.MinConfidence = &d
	}
	var err error
	if f.Limit, err = queryInt(r, "limit", 50, 1, 200); err != nil {
		return f, err
	}
	if f.Offset, err = queryInt(r, "offset", 0, 0, 1_000_000); err != nil {
		return f, err
	}
	return f, nil
}

func (h *subscriptionHandlers) id(w http.ResponseWriter, r *http.Request) (uuid.UUID, bool) {
	id, err := pathUUID(r, "id", subdomain.ErrNotFound)
	if err != nil {
		h.fail(w, r, err)
		return uuid.Nil, false
	}
	return id, true
}

// ---- хендлеры -------------------------------------------------------------

// GET /subscriptions?state=&cadence=&card_id=&min_confidence=&limit=&offset=
func (h *subscriptionHandlers) list(w http.ResponseWriter, r *http.Request) {
	f, err := parseListFilter(r)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	items, err := h.svc.List(r.Context(), principal(r).UserID, f)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	WriteData(w, r, http.StatusOK, toSubscriptionDTOs(items))
}

// GET /subscriptions/with-history — подписки вместе с историями списаний.
func (h *subscriptionHandlers) listWithHistory(w http.ResponseWriter, r *http.Request) {
	f, err := parseListFilter(r)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	items, err := h.svc.ListWithHistory(r.Context(), principal(r).UserID, f)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	out := make([]subscriptionWithHistoryDTO, 0, len(items))
	for _, it := range items {
		out = append(out, subscriptionWithHistoryDTO{
			subscriptionDTO: toSubscriptionDTO(it.Item), History: toHistoryDTOs(it.History),
		})
	}
	WriteData(w, r, http.StatusOK, out)
}

// GET /subscriptions/{id}?include=history&months=12
func (h *subscriptionHandlers) get(w http.ResponseWriter, r *http.Request) {
	id, ok := h.id(w, r)
	if !ok {
		return
	}
	q := r.URL.Query()
	months, err := queryInt(r, "months", usecase.DefaultHistoryMonths, 1, 120)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	switch inc := q.Get("include"); inc {
	case "":
	case "history":
		it, err := h.svc.GetWithHistory(r.Context(), principal(r).UserID, id, months)
		if err != nil {
			h.fail(w, r, err)
			return
		}
		WriteData(w, r, http.StatusOK, subscriptionWithHistoryDTO{
			subscriptionDTO: toSubscriptionDTO(it.Item), History: toHistoryDTOs(it.History),
		})
		return
	default:
		h.fail(w, r, validation.New("include", "допустимое значение: history"))
		return
	}
	it, err := h.svc.Get(r.Context(), principal(r).UserID, id)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	WriteData(w, r, http.StatusOK, toSubscriptionDTO(*it))
}

// GET /subscriptions/{id}/history?from=YYYY-MM-DD&to=YYYY-MM-DD (границы включительно, необязательны)
func (h *subscriptionHandlers) history(w http.ResponseWriter, r *http.Request) {
	id, ok := h.id(w, r)
	if !ok {
		return
	}
	var from, to *time.Time
	for _, p := range []struct {
		name string
		dst  **time.Time
	}{{"from", &from}, {"to", &to}} {
		if s := r.URL.Query().Get(p.name); s != "" {
			d, err := parseDate(p.name, s)
			if err != nil {
				h.fail(w, r, err)
				return
			}
			*p.dst = &d
		}
	}
	hs, err := h.svc.History(r.Context(), principal(r).UserID, id, from, to)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	WriteData(w, r, http.StatusOK, toHistoryDTOs(hs))
}

// GET /subscriptions/{id}/transactions
func (h *subscriptionHandlers) transactions(w http.ResponseWriter, r *http.Request) {
	id, ok := h.id(w, r)
	if !ok {
		return
	}
	txs, err := h.svc.Transactions(r.Context(), principal(r).UserID, id)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	out := make([]txDTO, 0, len(txs))
	for _, t := range txs {
		out = append(out, toTxDTO(t))
	}
	WriteData(w, r, http.StatusOK, out)
}

// POST /subscriptions — ручное добавление.
func (h *subscriptionHandlers) create(w http.ResponseWriter, r *http.Request) {
	var req createSubscriptionRequest
	if err := decodeJSON(w, r, &req, false); err != nil {
		h.fail(w, r, err)
		return
	}
	if err := validateStruct(req); err != nil {
		h.fail(w, r, err)
		return
	}
	in, err := req.toInput()
	if err != nil {
		h.fail(w, r, err)
		return
	}
	it, created, err := h.svc.CreateManual(r.Context(), principal(r).UserID, in)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	// 201 - создана новая подписка; 200 - запрос слит с уже существующей (тот же id).
	status := http.StatusCreated
	if !created {
		status = http.StatusOK
	}
	WriteData(w, r, status, toSubscriptionDTO(*it))
}

func (req createSubscriptionRequest) toInput() (usecase.CreateInput, error) {
	var in usecase.CreateInput
	amount, err := parseDecimal("amount", req.Amount)
	if err != nil {
		return in, err
	}
	prev, err := parseOptDecimal("previous_amount", req.PreviousAmount)
	if err != nil {
		return in, err
	}
	next, err := parseDate("next_expected_date", req.NextExpectedDate)
	if err != nil {
		return in, err
	}
	first, err := parseOptDate("first_seen_date", req.FirstSeenDate)
	if err != nil {
		return in, err
	}
	last, err := parseOptDate("last_seen_date", req.LastSeenDate)
	if err != nil {
		return in, err
	}
	cardID, err := parseOptUUID("card_id", req.CardID)
	if err != nil {
		return in, err
	}
	return usecase.CreateInput{
		MerchantName: req.MerchantName, Amount: amount, PreviousAmount: prev, Currency: req.Currency,
		Cadence: subdomain.Cadence(req.Cadence), NextExpectedDate: next, FirstSeenDate: first, LastSeenDate: last,
		CardID: cardID, CardLast4: req.CardLast4, IsTrial: req.IsTrial, Explanation: req.Explanation,
		State: subdomain.State(req.State), Title: req.Title,
	}, nil
}

// PATCH /subscriptions/{id}
func (h *subscriptionHandlers) update(w http.ResponseWriter, r *http.Request) {
	id, ok := h.id(w, r)
	if !ok {
		return
	}
	var req updateSubscriptionRequest
	if err := decodeJSON(w, r, &req, false); err != nil {
		h.fail(w, r, err)
		return
	}
	if err := validateStruct(req); err != nil {
		h.fail(w, r, err)
		return
	}
	in, err := req.toInput()
	if err != nil {
		h.fail(w, r, err)
		return
	}
	it, err := h.svc.Update(r.Context(), principal(r).UserID, id, in)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	WriteData(w, r, http.StatusOK, toSubscriptionDTO(*it))
}

func (req updateSubscriptionRequest) toInput() (usecase.UpdateInput, error) {
	var in usecase.UpdateInput
	var err error
	if in.Amount, err = parseOptDecimal("amount", req.Amount); err != nil {
		return in, err
	}
	if req.Cadence != nil {
		c := subdomain.Cadence(*req.Cadence)
		in.Cadence = &c
	}
	var next *time.Time
	if next, err = parseOptDate("next_expected_date", req.NextExpectedDate); err != nil {
		return in, err
	}
	in.NextExpectedDate = next
	if in.CardID, err = parseOptUUID("card_id", req.CardID); err != nil {
		return in, err
	}
	in.Title, in.IsTrial, in.Explanation = req.Title, req.IsTrial, req.Explanation
	return in, nil
}

// POST /subscriptions/{id}/confirm|hide|reject|restore - без тела, ответ 200 с подпиской.
func (h *subscriptionHandlers) action(a subdomain.Action) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := h.id(w, r)
		if !ok {
			return
		}
		it, err := h.svc.ChangeState(r.Context(), principal(r).UserID, id, a)
		if err != nil {
			h.fail(w, r, err)
			return
		}
		WriteData(w, r, http.StatusOK, toSubscriptionDTO(*it))
	}
}

type stateActionRequest struct {
	Action string `json:"action" validate:"required"`
}

// POST /subscriptions/{id}/state {"action": "confirm"|"hide"|"reject"|"restore"} - та же логика одним вызовом.
func (h *subscriptionHandlers) state(w http.ResponseWriter, r *http.Request) {
	id, ok := h.id(w, r)
	if !ok {
		return
	}
	var req stateActionRequest
	if err := decodeJSON(w, r, &req, false); err != nil {
		h.fail(w, r, err)
		return
	}
	if err := validateStruct(req); err != nil {
		h.fail(w, r, err)
		return
	}
	it, err := h.svc.ChangeState(r.Context(), principal(r).UserID, id, subdomain.Action(req.Action))
	if err != nil {
		h.fail(w, r, err)
		return
	}
	WriteData(w, r, http.StatusOK, toSubscriptionDTO(*it))
}

// DELETE /subscriptions/{id}
func (h *subscriptionHandlers) delete(w http.ResponseWriter, r *http.Request) {
	id, ok := h.id(w, r)
	if !ok {
		return
	}
	if err := h.svc.Delete(r.Context(), principal(r).UserID, id); err != nil {
		h.fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
