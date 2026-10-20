package httpapi

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	datagenerator "subscriptions_analyze/internal/core/data_generator"
	"subscriptions_analyze/internal/platform/validation"
)

type syntheticHandlers struct {
	svc *datagenerator.Service
	log *slog.Logger
}

func (h *syntheticHandlers) fail(w http.ResponseWriter, r *http.Request, err error) {
	HandleError(w, r, h.log, err)
}

// rejectForeignUser: user_id в теле не нужен — пользователь берётся из JWT. Свой id игнорируется,
// чужой — 403 (генерировать данные можно только для себя).
func (h *syntheticHandlers) rejectForeignUser(w http.ResponseWriter, r *http.Request, bodyUserID *string) bool {
	if bodyUserID == nil || *bodyUserID == "" || *bodyUserID == principal(r).UserID.String() {
		return false
	}
	WriteError(w, r, http.StatusForbidden, "FORBIDDEN", "Генерировать данные можно только для себя: user_id берётся из токена", nil)
	return true
}

type generateCardsRequest struct {
	UserID *string `json:"user_id"`
	Count  *int    `json:"count"`
	Seed   *int64  `json:"seed"`
}

type generateHistoryRequest struct {
	UserID    *string  `json:"user_id"`
	Months    *int     `json:"months"`
	From      *string  `json:"from"`
	To        *string  `json:"to"`
	Scenarios []string `json:"scenarios"`
	CardIDs   []string `json:"card_ids"`
	Seed      *int64   `json:"seed"`
}

type generateSubscriptionRequest struct {
	UserID       *string      `json:"user_id"`
	Scenario     string       `json:"scenario"`
	Cadence      string       `json:"cadence"`
	MerchantName *string      `json:"merchant_name" validate:"omitempty,max=255"`
	Amount       *json.Number `json:"amount"`
	CardID       *string      `json:"card_id"`
	From         *string      `json:"from"`
	To           *string      `json:"to"`
	Seed         *int64       `json:"seed"`
}

func (h *syntheticHandlers) generateCards(w http.ResponseWriter, r *http.Request) {
	var req generateCardsRequest
	if err := decodeJSON(w, r, &req, true); err != nil {
		h.fail(w, r, err)
		return
	}
	if h.rejectForeignUser(w, r, req.UserID) {
		return
	}
	res, err := h.svc.GenerateCards(r.Context(), principal(r).UserID, datagenerator.CardsInput{Count: req.Count, Seed: req.Seed})
	if err != nil {
		h.fail(w, r, err)
		return
	}
	WriteData(w, r, http.StatusCreated, map[string]any{"seed": res.Seed, "cards": toCardDTOs(res.Cards)})
}

func (h *syntheticHandlers) generateHistory(w http.ResponseWriter, r *http.Request) {
	var req generateHistoryRequest
	if err := decodeJSON(w, r, &req, true); err != nil {
		h.fail(w, r, err)
		return
	}
	if h.rejectForeignUser(w, r, req.UserID) {
		return
	}
	var v validation.Collector
	from, err := parseOptDate("from", req.From)
	if err != nil {
		v.Add("from", "дата в формате ГГГГ-ММ-ДД")
	}
	to, err := parseOptDate("to", req.To)
	if err != nil {
		v.Add("to", "дата в формате ГГГГ-ММ-ДД")
	}
	cardIDs := make([]uuid.UUID, 0, len(req.CardIDs))
	for _, s := range req.CardIDs {
		id, err := uuid.Parse(s)
		if err != nil {
			v.Add("card_ids", "некорректный идентификатор карты: "+s)
			break
		}
		cardIDs = append(cardIDs, id)
	}
	if err := v.Err(); err != nil {
		h.fail(w, r, err)
		return
	}
	res, err := h.svc.GenerateHistory(r.Context(), principal(r).UserID, datagenerator.HistoryInput{
		Months: req.Months, From: from, To: to, Scenarios: req.Scenarios, CardIDs: cardIDs, Seed: req.Seed,
	})
	if err != nil {
		h.fail(w, r, err)
		return
	}
	WriteData(w, r, http.StatusCreated, map[string]any{
		"seed": res.Seed, "from": res.From.Format(dateLayout), "to": res.To.Format(dateLayout),
		"cards_used": res.CardsUsed, "cards_created": toCardDTOs(res.CardsCreated),
		"transactions_created": res.TransactionsCreated, "scenarios": res.Scenarios, "skipped": nonNil(res.Skipped),
	})
}

func (h *syntheticHandlers) generateSubscription(w http.ResponseWriter, r *http.Request) {
	var req generateSubscriptionRequest
	if err := decodeJSON(w, r, &req, false); err != nil {
		h.fail(w, r, err)
		return
	}
	if err := validateStruct(req); err != nil {
		h.fail(w, r, err)
		return
	}
	if h.rejectForeignUser(w, r, req.UserID) {
		return
	}
	var v validation.Collector
	from, err := parseOptDate("from", req.From)
	if err != nil {
		v.Add("from", "дата в формате ГГГГ-ММ-ДД")
	}
	to, err := parseOptDate("to", req.To)
	if err != nil {
		v.Add("to", "дата в формате ГГГГ-ММ-ДД")
	}
	cardID, err := parseOptUUID("card_id", req.CardID)
	if err != nil {
		v.Add("card_id", "некорректный идентификатор")
	}
	var amount *decimal.Decimal
	if req.Amount != nil {
		a, err := decimal.NewFromString(string(*req.Amount))
		if err != nil {
			v.Add("amount", "некорректная сумма")
		}
		amount = &a
	}
	if err := v.Err(); err != nil {
		h.fail(w, r, err)
		return
	}
	res, err := h.svc.GenerateSubscription(r.Context(), principal(r).UserID, datagenerator.SubscriptionInput{
		Scenario: req.Scenario, Cadence: req.Cadence, MerchantName: req.MerchantName, Amount: amount,
		CardID: cardID, From: from, To: to, Seed: req.Seed,
	})
	if err != nil {
		h.fail(w, r, err)
		return
	}
	WriteData(w, r, http.StatusCreated, map[string]any{
		"seed": res.Seed, "from": res.From.Format(dateLayout), "to": res.To.Format(dateLayout),
		"card_id": res.CardID, "cards_created": toCardDTOs(res.CardsCreated),
		"transactions_created": res.TransactionsCreated, "scenario": res.Scenario,
	})
}

func (h *syntheticHandlers) reset(w http.ResponseWriter, r *http.Request) {
	res, err := h.svc.Reset(r.Context(), principal(r).UserID)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	WriteData(w, r, http.StatusOK, map[string]any{
		"deleted_cards": res.DeletedCards, "deleted_transactions": res.DeletedTransactions,
	})
}

// scenarios — справочник: алиасы групп и все точные имена сценариев.
func (h *syntheticHandlers) scenarios(w http.ResponseWriter, r *http.Request) {
	type item struct {
		Kind         datagenerator.ScenarioKind `json:"kind"`
		Description  string                     `json:"description"`
		Subscription bool                       `json:"subscription"`
		Cadence      string                     `json:"cadence,omitempty"`
	}
	var list []item
	for _, s := range datagenerator.Scenarios() {
		list = append(list, item{s.Kind, s.Description, s.Subscription, s.Cadence})
	}
	WriteData(w, r, http.StatusOK, map[string]any{"aliases": datagenerator.ScenarioAliases(), "scenarios": list})
}

func nonNil(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}
