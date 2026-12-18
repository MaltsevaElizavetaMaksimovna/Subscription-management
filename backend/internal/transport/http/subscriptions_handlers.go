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
	ID     string `json:"id" format:"uuid" example:"e4b1c2d3-7a8f-4b90-a1c2-3d4e5f6a7b8c"`
	UserID string `json:"user_id" format:"uuid" example:"3f2b8c1e-5a4d-4c0e-9d1a-7b6f2e8a9c10"`

	MerchantName string  `json:"merchant_name" example:"Netflix"`
	MerchantIcon *string `json:"merchant_icon,omitempty" example:"https://cdn.example.com/icons/netflix.png"`
	// Title — название для показа: заданное пользователем, иначе равно merchant_name; не пустое.
	Title string `json:"title" example:"Netflix Premium"`

	// Status — вычисляемый статус (в БД не хранится): skipped - ожидаемая дата списания прошла больше чем на 3 дня;
	// trial - пробный период; upcoming - до списания не больше 7 дней; paid - иначе.
	Status string  `json:"status" enums:"paid,upcoming,trial,skipped" example:"upcoming"`
	Amount float64 `json:"amount" example:"799"` // типичная сумма списания, с точностью до копеек

	PreviousAmount *float64 `json:"previous_amount,omitempty" example:"599"` // сумма до последнего изменения цены
	Currency       string   `json:"currency" example:"RUB"`
	Cadence        string   `json:"cadence" enums:"weekly,monthly,yearly" example:"monthly"`

	ConfidenceScore float64 `json:"confidence_score" minimum:"0" maximum:"1" example:"0.95"` // уверенность распознавания, 0..1

	NextExpectedDate string `json:"next_expected_date" format:"date" example:"2026-12-03"`
	FirstSeenDate    string `json:"first_seen_date" format:"date" example:"2025-12-03"`
	LastSeenDate     string `json:"last_seen_date" format:"date" example:"2026-11-03"`

	CardLast4 string `json:"card_last4" example:"4242"` // последние 4 цифры карты; пустая строка, если карта не указана
	IsTrial   bool   `json:"is_trial" example:"false"`

	Explanation string `json:"explanation" example:"Регулярные списания раз в месяц на одну и ту же сумму"` // почему операция признана подпиской

	// State — решение пользователя о подписке: pending - найдена, ждёт подтверждения; active - подтверждена
	// (или добавлена вручную); hidden - скрыта; rejected - отклонена («это не подписка»).
	State string `json:"state" enums:"active,hidden,rejected,pending" example:"active"`
	// PreviousState — состояние до hide/reject (active | pending); null у остальных.
	PreviousState *string `json:"previous_state" extensions:"x-nullable" enums:"active,pending" example:"active"`
	IsManual      bool    `json:"is_manual" example:"false"` // подписка добавлена вручную
} // @name Subscription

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
	ID             uuid.UUID  `json:"id" format:"uuid" example:"a0b1c2d3-e4f5-4a6b-8c7d-9e0f1a2b3c4d"`
	SubscriptionID uuid.UUID  `json:"subscription_id" format:"uuid" example:"e4b1c2d3-7a8f-4b90-a1c2-3d4e5f6a7b8c"`
	TransactionID  *uuid.UUID `json:"transaction_id,omitempty" format:"uuid" example:"c1a8e3f7-6b2d-4d90-b4c5-0e9f1a2b3c4d"` // нет у записей source = manual / corrected
	CardID         *uuid.UUID `json:"card_id,omitempty" format:"uuid" example:"5d0e7a14-8c3b-4f26-9a1e-2b6c4d8f0e37"`
	Amount         float64    `json:"amount" example:"799"`
	Currency       string     `json:"currency" example:"RUB"`
	ChargedAt      string     `json:"charged_at" format:"date" example:"2026-11-03"`
	Source         string     `json:"source" enums:"detected,manual,corrected" example:"detected"` // detected - найдено по операции; manual - добавлено вручную; corrected - правка суммы пользователем
} // @name AmountHistoryEntry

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
	History []historyDTO `json:"history"` // история списаний, новые записи - по дате charged_at
} // @name SubscriptionWithHistory

// ---- запросы --------------------------------------------------------------

type createSubscriptionRequest struct {
	MerchantName     string       `json:"merchant_name" validate:"required,max=255" maxLength:"255" example:"Netflix"` // должно содержать буквы или цифры
	Title            *string      `json:"title" validate:"omitempty,max=255" extensions:"x-nullable" maxLength:"255" example:"Netflix Premium"`
	Amount           json.Number  `json:"amount" validate:"required" swaggertype:"number" example:"799.00"`              // > 0, не более 2 знаков после запятой
	PreviousAmount   *json.Number `json:"previous_amount" swaggertype:"number" extensions:"x-nullable" example:"599.00"` // те же ограничения, что у amount
	Currency         string       `json:"currency" validate:"max=3" maxLength:"3" default:"RUB" example:"RUB"`           // трёхбуквенный код
	Cadence          string       `json:"cadence" validate:"required" enums:"weekly,monthly,yearly" example:"monthly"`
	NextExpectedDate string       `json:"next_expected_date" validate:"required" format:"date" example:"2026-12-03"`
	FirstSeenDate    *string      `json:"first_seen_date" format:"date" extensions:"x-nullable" example:"2025-12-03"`                        // по умолчанию - сегодня; не позже last_seen_date
	LastSeenDate     *string      `json:"last_seen_date" format:"date" extensions:"x-nullable" example:"2026-11-03"`                         // по умолчанию - сегодня
	CardID           *string      `json:"card_id" format:"uuid" extensions:"x-nullable" example:"5d0e7a14-8c3b-4f26-9a1e-2b6c4d8f0e37"`      // своя привязанная карта
	CardLast4        *string      `json:"card_last4" validate:"omitempty,max=4" pattern:"^[0-9]{4}$" extensions:"x-nullable" example:"4242"` // ровно 4 цифры; при card_id должно совпадать с картой
	IsTrial          bool         `json:"is_trial" default:"false"`
	Explanation      string       `json:"explanation" validate:"max=1000" maxLength:"1000" example:"Добавлена вручную"`
	State            string       `json:"state" enums:"active,hidden,rejected,pending" default:"active" example:"active"` // при слиянии с существующей подпиской игнорируется: всегда active
} // @name CreateSubscriptionRequest

// updateSubscriptionRequest — PATCH /subscriptions/{id}: все поля необязательны, нужно хотя бы одно.
// Статус меняется только действиями /confirm, /hide, /reject, /restore.
type updateSubscriptionRequest struct {
	Title            *string      `json:"title" validate:"omitempty,max=255" extensions:"x-nullable" maxLength:"255" example:"Netflix Premium"` // не может быть пустым
	Amount           *json.Number `json:"amount" swaggertype:"number" extensions:"x-nullable" example:"899.00"`                                 // > 0, не более 2 знаков; старая сумма уйдёт в previous_amount
	Cadence          *string      `json:"cadence" enums:"weekly,monthly,yearly" extensions:"x-nullable" example:"yearly"`
	NextExpectedDate *string      `json:"next_expected_date" format:"date" extensions:"x-nullable" example:"2026-12-03"`
	CardID           *string      `json:"card_id" format:"uuid" extensions:"x-nullable" example:"5d0e7a14-8c3b-4f26-9a1e-2b6c4d8f0e37"` // своя привязанная карта
	IsTrial          *bool        `json:"is_trial" extensions:"x-nullable" example:"false"`
	Explanation      *string      `json:"explanation" validate:"omitempty,max=1000" extensions:"x-nullable" maxLength:"1000" example:"Семейный тариф"`
} // @name UpdateSubscriptionRequest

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
//
// @Summary Список подписок
// @Description Подписки пользователя с вычисляемым статусом. Сортировка: по ближайшей ожидаемой дате списания, затем по убыванию уверенности.
// @Description Общее число записей не возвращается.
// @Tags Subscriptions
// @Produce json
// @Security BearerAuth
// @Param state query []string false "Фильтр по состоянию (можно несколько через запятую). Без параметра - подписки во всех состояниях" collectionFormat(csv) Enums(active,hidden,rejected,pending)
// @Param cadence query string false "Фильтр по периодичности" Enums(weekly,monthly,yearly)
// @Param card_id query string false "Только подписки этой карты" format(uuid)
// @Param min_confidence query number false "Минимальная уверенность распознавания" minimum(0) maximum(1)
// @Param limit query int false "Размер страницы" minimum(1) maximum(200) default(50)
// @Param offset query int false "Смещение" minimum(0) maximum(1000000) default(0)
// @Success 200 {object} successEnvelope{data=[]subscriptionDTO}
// @Failure 400 {object} errorEnvelope "VALIDATION_ERROR - ошибка валидации; в error.details поле → сообщение"
// @Failure 401 {object} errorEnvelope "UNAUTHORIZED, TOKEN_EXPIRED, SESSION_REVOKED"
// @Failure 500 {object} errorEnvelope "INTERNAL"
// @Router /subscriptions [get]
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
//
// @Summary Список подписок вместе с историей списаний
// @Description Те же фильтры и сортировка, что у GET /subscriptions, но в каждую подписку вложено поле history.
// @Tags Subscriptions
// @Produce json
// @Security BearerAuth
// @Param state query []string false "Фильтр по состоянию (можно несколько через запятую). Без параметра - подписки во всех состояниях" collectionFormat(csv) Enums(active,hidden,rejected,pending)
// @Param cadence query string false "Фильтр по периодичности" Enums(weekly,monthly,yearly)
// @Param card_id query string false "Только подписки этой карты" format(uuid)
// @Param min_confidence query number false "Минимальная уверенность распознавания" minimum(0) maximum(1)
// @Param limit query int false "Размер страницы" minimum(1) maximum(200) default(50)
// @Param offset query int false "Смещение" minimum(0) maximum(1000000) default(0)
// @Success 200 {object} successEnvelope{data=[]subscriptionWithHistoryDTO}
// @Failure 400 {object} errorEnvelope "VALIDATION_ERROR - ошибка валидации; в error.details поле → сообщение"
// @Failure 401 {object} errorEnvelope "UNAUTHORIZED, TOKEN_EXPIRED, SESSION_REVOKED"
// @Failure 500 {object} errorEnvelope "INTERNAL"
// @Router /subscriptions/with-history [get]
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
//
// @Summary Получить подписку
// @Description С параметром include=history в ответ добавляется поле history за последние months месяцев (по умолчанию 12).
// @Tags Subscriptions
// @Produce json
// @Security BearerAuth
// @Param id path string true "ID подписки" format(uuid)
// @Param include query string false "Добавить историю списаний" Enums(history)
// @Param months query int false "Глубина истории в месяцах (только вместе с include=history)" minimum(1) maximum(120) default(12)
// @Success 200 {object} successEnvelope{data=subscriptionWithHistoryDTO} "Если include=history; без него в data лежит обычный объект Subscription"
// @Failure 400 {object} errorEnvelope "VALIDATION_ERROR - ошибка валидации; в error.details поле → сообщение"
// @Failure 401 {object} errorEnvelope "UNAUTHORIZED, TOKEN_EXPIRED, SESSION_REVOKED"
// @Failure 404 {object} errorEnvelope "SUBSCRIPTION_NOT_FOUND - подписка не найдена (в том числе чужая или некорректный ID)"
// @Failure 500 {object} errorEnvelope "INTERNAL"
// @Router /subscriptions/{id} [get]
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
//
// @Summary История списаний подписки
// @Description Записи об изменении суммы и списаниях. Границы периода по дате списания включительные и необязательные.
// @Tags Subscriptions
// @Produce json
// @Security BearerAuth
// @Param id path string true "ID подписки" format(uuid)
// @Param from query string false "Начало периода, ГГГГ-ММ-ДД" format(date)
// @Param to query string false "Конец периода, ГГГГ-ММ-ДД" format(date)
// @Success 200 {object} successEnvelope{data=[]historyDTO}
// @Failure 400 {object} errorEnvelope "VALIDATION_ERROR - ошибка валидации; в error.details поле → сообщение"
// @Failure 401 {object} errorEnvelope "UNAUTHORIZED, TOKEN_EXPIRED, SESSION_REVOKED"
// @Failure 404 {object} errorEnvelope "SUBSCRIPTION_NOT_FOUND - подписка не найдена (в том числе чужая или некорректный ID)"
// @Failure 500 {object} errorEnvelope "INTERNAL"
// @Router /subscriptions/{id}/history [get]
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
//
// @Summary Операции, из которых собрана подписка
// @Tags Subscriptions
// @Produce json
// @Security BearerAuth
// @Param id path string true "ID подписки" format(uuid)
// @Success 200 {object} successEnvelope{data=[]txDTO}
// @Failure 401 {object} errorEnvelope "UNAUTHORIZED, TOKEN_EXPIRED, SESSION_REVOKED"
// @Failure 404 {object} errorEnvelope "SUBSCRIPTION_NOT_FOUND - подписка не найдена (в том числе чужая или некорректный ID)"
// @Failure 500 {object} errorEnvelope "INTERNAL"
// @Router /subscriptions/{id}/transactions [get]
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
//
// @Summary Добавить подписку вручную
// @Description Создаёт подписку с is_manual = true; без state она сразу active.
// @Description Слияние: если у пользователя уже есть подписка с тем же получателем (регистр, пробелы, пунктуация и суффиксы вроде .COM не важны) и той же периодичностью, новая не создаётся: существующая обновляется данными запроса, получает state = active и is_manual = true, и возвращается она же с кодом 200.
// @Description В историю суммы пишется запись source = manual на last_seen_date (по умолчанию - сегодня).
// @Tags Subscriptions
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param body body createSubscriptionRequest true "Данные подписки"
// @Success 201 {object} successEnvelope{data=subscriptionDTO} "Создана новая подписка"
// @Success 200 {object} successEnvelope{data=subscriptionDTO} "Запрос слит с существующей подпиской (тот же id)"
// @Failure 400 {object} errorEnvelope "VALIDATION_ERROR - некорректный JSON или ошибка валидации; в error.details поле → сообщение"
// @Failure 401 {object} errorEnvelope "UNAUTHORIZED, TOKEN_EXPIRED, SESSION_REVOKED"
// @Failure 404 {object} errorEnvelope "CARD_NOT_FOUND - указанная карта не найдена"
// @Failure 409 {object} errorEnvelope "SUBSCRIPTION_EXISTS - подписка на этого получателя с такой периодичностью уже есть"
// @Failure 500 {object} errorEnvelope "INTERNAL"
// @Router /subscriptions [post]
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
//
// @Summary Изменить подписку
// @Description Частичное обновление: все поля необязательны, но нужно передать хотя бы одно (иначе VALIDATION_ERROR с details.body).
// @Description Состояние (state) этим методом не меняется - используйте /confirm, /hide, /reject, /restore или /state.
// @Description При изменении amount старая сумма записывается в previous_amount, а в историю добавляется запись source = corrected на сегодняшнюю дату.
// @Description Смена cadence на ту, что уже есть у подписки на этого получателя, даёт 409 SUBSCRIPTION_EXISTS.
// @Tags Subscriptions
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "ID подписки" format(uuid)
// @Param body body updateSubscriptionRequest true "Изменяемые поля"
// @Success 200 {object} successEnvelope{data=subscriptionDTO}
// @Failure 400 {object} errorEnvelope "VALIDATION_ERROR - некорректный JSON или ошибка валидации; в error.details поле → сообщение"
// @Failure 401 {object} errorEnvelope "UNAUTHORIZED, TOKEN_EXPIRED, SESSION_REVOKED"
// @Failure 404 {object} errorEnvelope "SUBSCRIPTION_NOT_FOUND - подписка не найдена (в том числе чужая или некорректный ID)"
// @Failure 404 {object} errorEnvelope "CARD_NOT_FOUND - указанная карта не найдена"
// @Failure 409 {object} errorEnvelope "SUBSCRIPTION_EXISTS - подписка на этого получателя с такой периодичностью уже есть"
// @Failure 500 {object} errorEnvelope "INTERNAL"
// @Router /subscriptions/{id} [patch]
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
	Action string `json:"action" validate:"required" enums:"confirm,hide,reject,restore" example:"hide"`
} // @name StateActionRequest

// POST /subscriptions/{id}/state {"action": "confirm"|"hide"|"reject"|"restore"} - та же логика одним вызовом.
//
// @Summary Изменить состояние подписки
// @Description То же, что отдельные методы /confirm, /hide, /reject, /restore, но одним вызовом.
// @Description Допустимые переходы: confirm: pending → active; hide: active → hidden; reject: pending | active → rejected; restore: hidden | rejected → прежнее состояние (по умолчанию active).
// @Description Недопустимое действие из текущего состояния - 409 INVALID_STATE_TRANSITION.
// @Tags Subscriptions
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "ID подписки" format(uuid)
// @Param body body stateActionRequest true "Действие"
// @Success 200 {object} successEnvelope{data=subscriptionDTO}
// @Failure 400 {object} errorEnvelope "VALIDATION_ERROR - некорректный JSON или ошибка валидации; в error.details поле → сообщение"
// @Failure 401 {object} errorEnvelope "UNAUTHORIZED, TOKEN_EXPIRED, SESSION_REVOKED"
// @Failure 404 {object} errorEnvelope "SUBSCRIPTION_NOT_FOUND - подписка не найдена (в том числе чужая или некорректный ID)"
// @Failure 409 {object} errorEnvelope "INVALID_STATE_TRANSITION - действие недоступно из текущего state"
// @Failure 500 {object} errorEnvelope "INTERNAL"
// @Router /subscriptions/{id}/state [post]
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
//
// @Summary Удалить подписку
// @Description Удаляет подписку вместе с историей списаний.
// @Tags Subscriptions
// @Produce json
// @Security BearerAuth
// @Param id path string true "ID подписки" format(uuid)
// @Success 204 "Подписка удалена"
// @Failure 401 {object} errorEnvelope "UNAUTHORIZED, TOKEN_EXPIRED, SESSION_REVOKED"
// @Failure 404 {object} errorEnvelope "SUBSCRIPTION_NOT_FOUND - подписка не найдена (в том числе чужая или некорректный ID)"
// @Failure 500 {object} errorEnvelope "INTERNAL"
// @Router /subscriptions/{id} [delete]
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
