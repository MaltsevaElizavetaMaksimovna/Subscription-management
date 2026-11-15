// Package usecase модуля subscriptions: просмотр, ручное добавление и редактирование подписок,
// их история и операции. user_id всегда приходит от вызывающего (из JWT).
package usecase

import (
	"context"
	"errors"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	carddomain "subscriptions_analyze/internal/cards/domain"
	"subscriptions_analyze/internal/platform/clock"
	"subscriptions_analyze/internal/platform/validation"
	"subscriptions_analyze/internal/subscriptions/domain"
	txdomain "subscriptions_analyze/internal/transactions/domain"
)

const (
	maxMerchantRunes    = 255
	maxExplanationRunes = 1000
	// maxAmount — предел NUMERIC(12,2): 10 цифр до запятой.
	maxAmountStr = "10000000000"
)

var (
	last4Re    = regexp.MustCompile(`^[0-9]{4}$`)
	currencyRe = regexp.MustCompile(`^[A-Z]{3}$`)
	maxAmount  = decimal.RequireFromString(maxAmountStr)
)

// TxRunner выполняет fn в одной транзакции БД.
type TxRunner interface {
	WithTx(ctx context.Context, fn func(ctx context.Context) error) error
}

// Service — сценарии подписок.
type Service struct {
	Tx        TxRunner
	Subs      domain.SubscriptionRepository
	Amounts   domain.AmountHistoryRepository
	Merchants txdomain.MerchantRepository
	Cards     carddomain.CardRepository
	Clock     clock.Clock
}

// Item — подписка вместе с вычисленным отображаемым статусом.
type Item struct {
	domain.Subscription
	Status domain.Status
}

// ItemWithHistory — подписка с историей списаний.
type ItemWithHistory struct {
	Item
	History []domain.AmountHistory
}

func (s *Service) today() time.Time { return s.Clock.Now().UTC().Truncate(24 * time.Hour) }

func (s *Service) item(sub domain.Subscription) Item {
	return Item{Subscription: sub, Status: sub.DisplayStatus(s.today())}
}

// List возвращает подписки пользователя с отображаемым статусом.
func (s *Service) List(ctx context.Context, userID uuid.UUID, f domain.SubscriptionFilter) ([]Item, error) {
	subs, err := s.Subs.List(ctx, userID, f)
	if err != nil {
		return nil, err
	}
	out := make([]Item, 0, len(subs))
	for _, sub := range subs {
		out = append(out, s.item(sub))
	}
	return out, nil
}

// Get возвращает подписку пользователя; чужая или несуществующая — domain.ErrNotFound.
func (s *Service) Get(ctx context.Context, userID, id uuid.UUID) (*Item, error) {
	sub, err := s.Subs.GetByID(ctx, userID, id)
	if err != nil {
		return nil, err
	}
	it := s.item(*sub)
	return &it, nil
}

// History — история списаний подписки. Сначала проверяется, что подписка принадлежит пользователю.
// from/to (включительно) ограничивают период по дате списания; nil — без границы.
func (s *Service) History(ctx context.Context, userID, id uuid.UUID, from, to *time.Time) ([]domain.AmountHistory, error) {
	if from != nil && to != nil && from.After(*to) {
		return nil, validation.New("from", "не может быть позже to")
	}
	if _, err := s.Subs.GetByID(ctx, userID, id); err != nil {
		return nil, err
	}
	return s.Amounts.ListBySubscriptionRange(ctx, id, from, to)
}

// DefaultHistoryMonths — глубина истории в GET /subscriptions/{id}?include=history по умолчанию.
const DefaultHistoryMonths = 12

// GetWithHistory — подписка вместе с историей за последние months месяцев (считая от сегодняшней даты UTC).
func (s *Service) GetWithHistory(ctx context.Context, userID, id uuid.UUID, months int) (*ItemWithHistory, error) {
	if months <= 0 {
		months = DefaultHistoryMonths
	}
	it, err := s.Get(ctx, userID, id)
	if err != nil {
		return nil, err
	}
	from := s.today().AddDate(0, -months, 0)
	h, err := s.Amounts.ListBySubscriptionRange(ctx, id, &from, nil)
	if err != nil {
		return nil, err
	}
	return &ItemWithHistory{Item: *it, History: h}, nil
}

// Transactions — операции подписки (по ссылкам из истории). Подписка проверяется на владельца.
func (s *Service) Transactions(ctx context.Context, userID, id uuid.UUID) ([]txdomain.Transaction, error) {
	if _, err := s.Subs.GetByID(ctx, userID, id); err != nil {
		return nil, err
	}
	return s.Amounts.GetAllTransactionsBySubscription(ctx, userID, id)
}

// ListWithHistory — подписки пользователя вместе с историями (2 запроса вместо N+1).
func (s *Service) ListWithHistory(ctx context.Context, userID uuid.UUID, f domain.SubscriptionFilter) ([]ItemWithHistory, error) {
	items, err := s.List(ctx, userID, f)
	if err != nil {
		return nil, err
	}
	all, err := s.Amounts.ListByUser(ctx, userID)
	if err != nil {
		return nil, err
	}
	bySub := make(map[uuid.UUID][]domain.AmountHistory, len(items))
	for _, h := range all {
		bySub[h.SubscriptionID] = append(bySub[h.SubscriptionID], h)
	}
	out := make([]ItemWithHistory, 0, len(items))
	for _, it := range items {
		h := bySub[it.ID]
		if h == nil {
			h = []domain.AmountHistory{}
		}
		out = append(out, ItemWithHistory{Item: it, History: h})
	}
	return out, nil
}

// CreateInput — ручное добавление подписки.
type CreateInput struct {
	MerchantName     string
	Amount           decimal.Decimal
	PreviousAmount   *decimal.Decimal
	Currency         string // пусто -> RUB
	Cadence          domain.Cadence
	NextExpectedDate time.Time
	FirstSeenDate    *time.Time // по умолчанию: LastSeenDate либо сегодня
	LastSeenDate     *time.Time // если задана — создаётся ручная запись в истории
	CardID           *uuid.UUID
	CardLast4        *string
	IsTrial          bool
	Explanation      string
	State            domain.State // пусто → active
}

// validateAmount: > 0, не больше предела колонки, не более 2 знаков после запятой.
func validateAmount(field string, a decimal.Decimal, v *validation.Collector) {
	switch {
	case a.Sign() <= 0:
		v.Add(field, "сумма должна быть больше нуля")
	case a.GreaterThanOrEqual(maxAmount):
		v.Add(field, "слишком большая сумма")
	case !a.Round(2).Equal(a):
		v.Add(field, "не более 2 знаков после запятой")
	}
}

func validateExplanation(e string, v *validation.Collector) {
	if utf8.RuneCountInString(e) > maxExplanationRunes {
		v.Add("explanation", "слишком длинный текст (максимум 1000 символов)")
	}
}

// resolveCard проверяет карту (своя) и согласует card_last4: без явного значения берутся
// последние цифры карты, при явном — они должны совпадать.
func (s *Service) resolveCard(ctx context.Context, userID uuid.UUID, cardID *uuid.UUID, last4 *string) (*string, error) {
	if last4 != nil && !last4Re.MatchString(*last4) {
		return nil, validation.New("card_last4", "укажите ровно 4 цифры")
	}
	if cardID == nil {
		return last4, nil
	}
	c, err := s.Cards.GetByID(ctx, userID, *cardID) // чужая карта -> carddomain.ErrNotFound
	if err != nil {
		return nil, err
	}
	if !c.IsLinked || !c.IsActive { // непривязанная или удалённая карта недоступна, как чужая
		return nil, carddomain.ErrNotFound
	}
	if last4 != nil && *last4 != c.CardNumber {
		return nil, validation.New("card_last4", "не совпадает с последними цифрами выбранной карты")
	}
	n := c.CardNumber
	return &n, nil
}

// CreateManual добавляет подписку вручную (is_manual = true). Если у пользователя уже есть
// подписка на этого мерчанта с такой же периодичностью — domain.ErrConflict.
func (s *Service) CreateManual(ctx context.Context, userID uuid.UUID, in CreateInput) (*Item, error) {
	var v validation.Collector
	name := strings.TrimSpace(in.MerchantName)
	switch {
	case name == "":
		v.Add("merchant_name", "обязательное поле")
	case utf8.RuneCountInString(name) > maxMerchantRunes:
		v.Add("merchant_name", "слишком длинное название (максимум 255 символов)")
	}
	validateAmount("amount", in.Amount, &v)
	if in.PreviousAmount != nil {
		validateAmount("previous_amount", *in.PreviousAmount, &v)
	}
	currency := strings.ToUpper(strings.TrimSpace(in.Currency))
	if currency == "" {
		currency = domain.DefaultCurrency
	} else if !currencyRe.MatchString(currency) {
		v.Add("currency", "трёхбуквенный код валюты, например RUB")
	}
	if !in.Cadence.Valid() {
		v.Add("cadence", "допустимые значения: weekly, monthly, yearly")
	}
	if in.NextExpectedDate.IsZero() {
		v.Add("next_expected_date", "обязательное поле")
	}
	state := in.State
	if state == "" {
		state = domain.StateActive
	} else if !state.Valid() {
		v.Add("state", "допустимые значения: active, hidden, rejected, pending")
	}
	validateExplanation(in.Explanation, &v)

	today := s.today()
	first, last := today, today
	switch {
	case in.FirstSeenDate != nil && in.LastSeenDate != nil:
		first, last = *in.FirstSeenDate, *in.LastSeenDate
	case in.FirstSeenDate != nil:
		first, last = *in.FirstSeenDate, *in.FirstSeenDate
	case in.LastSeenDate != nil:
		first, last = *in.LastSeenDate, *in.LastSeenDate
	}
	if first.After(last) {
		v.Add("first_seen_date", "не может быть позже last_seen_date")
	}
	if err := v.Err(); err != nil {
		return nil, err
	}

	var out *domain.Subscription
	err := s.Tx.WithTx(ctx, func(ctx context.Context) error {
		last4, err := s.resolveCard(ctx, userID, in.CardID, in.CardLast4)
		if err != nil {
			return err
		}
		m, err := s.Merchants.GetOrCreateByName(ctx, name)
		if err != nil {
			return err
		}
		sub := &domain.Subscription{
			UserID: userID, CardID: in.CardID, MerchantID: m.ID, State: state,
			IsManual: true, IsTrial: in.IsTrial, ConfidenceScore: decimal.NewFromInt(1),
			Cadence: in.Cadence, TypicalAmount: in.Amount, PreviousAmount: in.PreviousAmount,
			Currency: currency, CardLast4: last4,
			NextExpectedDate: in.NextExpectedDate, FirstSeenDate: first, LastSeenDate: last,
			Explanation: strings.TrimSpace(in.Explanation),
		}
		if err := s.Subs.Create(ctx, sub); err != nil {
			return err
		}
		if in.LastSeenDate != nil { // пользователь указал дату последнего списания → ручная запись в истории
			h := &domain.AmountHistory{
				SubscriptionID: sub.ID, CardID: in.CardID, Amount: in.Amount, Currency: currency,
				ChargedAt: last, Source: domain.SourceManual,
			}
			if err := s.Amounts.Upsert(ctx, h); err != nil {
				return err
			}
		}
		out, err = s.Subs.GetByID(ctx, userID, sub.ID) // с данными мерчанта (JOIN)
		return err
	})
	if err != nil {
		return nil, err
	}
	it := s.item(*out)
	return &it, nil
}

// ---- смена статуса --------------------------------------------------------

// ChangeState применяет действие (confirm/hide/reject/restore) к подписке пользователя.
// Проверка текущего статуса и запись previous_state идут в одной транзакции; чужая или
// несуществующая подписка - domain.ErrNotFound, недопустимое действие - domain.ErrInvalidTransition.
func (s *Service) ChangeState(ctx context.Context, userID, id uuid.UUID, action domain.Action) (*Item, error) {
	if !action.Valid() {
		return nil, validation.New("action", "допустимые значения: confirm, hide, reject, restore")
	}
	err := s.Tx.WithTx(ctx, func(ctx context.Context) error {
		sub, err := s.Subs.GetByID(ctx, userID, id)
		if err != nil {
			return err
		}
		tr, err := domain.ApplyAction(sub.State, sub.PreviousState, action)
		if err != nil {
			return err
		}
		return s.Subs.UpdateState(ctx, userID, id, sub.State, tr.State, tr.PreviousState)
	})
	if err != nil {
		return nil, err
	}
	return s.Get(ctx, userID, id)
}

// Confirm: pending -> active.
func (s *Service) Confirm(ctx context.Context, userID, id uuid.UUID) (*Item, error) {
	return s.ChangeState(ctx, userID, id, domain.ActionConfirm)
}

// Hide: active -> hidden.
func (s *Service) Hide(ctx context.Context, userID, id uuid.UUID) (*Item, error) {
	return s.ChangeState(ctx, userID, id, domain.ActionHide)
}

// Reject: pending | active -> rejected.
func (s *Service) Reject(ctx context.Context, userID, id uuid.UUID) (*Item, error) {
	return s.ChangeState(ctx, userID, id, domain.ActionReject)
}

// Restore: hidden | rejected -> прежнее состояние (по умолчанию active).
func (s *Service) Restore(ctx context.Context, userID, id uuid.UUID) (*Item, error) {
	return s.ChangeState(ctx, userID, id, domain.ActionRestore)
}

// ---- редактирование -------------------------------------------------------

// UpdateInput — частичное обновление (nil — поле не меняется). Изменяются только эти поля;
// состояние (state) меняется отдельными действиями (ChangeState), а previous_amount и card_last4
// вычисляются сервером. Очистить explanation можно пустой строкой.
type UpdateInput struct {
	Title            *string
	Amount           *decimal.Decimal
	Cadence          *domain.Cadence
	NextExpectedDate *time.Time
	CardID           *uuid.UUID
	IsTrial          *bool
	Explanation      *string
}

func (in UpdateInput) empty() bool {
	return in.Title == nil && in.Amount == nil && in.Cadence == nil && in.NextExpectedDate == nil &&
		in.CardID == nil && in.IsTrial == nil && in.Explanation == nil
}

// Update меняет подписку пользователя и возвращает её актуальное состояние.
//
//   - cadence: если у пользователя уже есть подписка на этого получателя с новой периодичностью,
//     уникальный индекс даёт domain.ErrConflict (409 SUBSCRIPTION_EXISTS);
//   - card_id: своя привязанная карта (иначе carddomain.ErrNotFound), card_last4 обновляется автоматически;
//   - amount: если сумма изменилась, старая пишется в previous_amount, а в историю добавляется запись
//     source=corrected с новой суммой на сегодняшнюю дату (UTC). Вторая правка в тот же день перезаписывает
//     первую запись, при этом previous_amount остаётся суммой до первой правки за этот день.
func (s *Service) Update(ctx context.Context, userID, id uuid.UUID, in UpdateInput) (*Item, error) {
	var v validation.Collector
	if in.empty() {
		return nil, validation.New("body", "не указано ни одного поля для обновления")
	}
	var title *string
	if in.Title != nil {
		t := strings.TrimSpace(*in.Title)
		switch {
		case t == "":
			v.Add("title", "название не может быть пустым")
		case utf8.RuneCountInString(t) > maxMerchantRunes:
			v.Add("title", "слишком длинное название (максимум 255 символов)")
		}
		title = &t
	}
	if in.Amount != nil {
		validateAmount("amount", *in.Amount, &v)
	}
	if in.Cadence != nil && !in.Cadence.Valid() {
		v.Add("cadence", "допустимые значения: weekly, monthly, yearly")
	}
	var explanation *string
	if in.Explanation != nil {
		e := strings.TrimSpace(*in.Explanation)
		validateExplanation(e, &v)
		explanation = &e
	}
	if err := v.Err(); err != nil {
		return nil, err
	}

	err := s.Tx.WithTx(ctx, func(ctx context.Context) error {
		sub, err := s.Subs.GetByID(ctx, userID, id) // 404 для чужой подписки
		if err != nil {
			return err
		}
		last4, err := s.resolveCard(ctx, userID, in.CardID, nil)
		if err != nil {
			return err
		}
		upd := domain.SubscriptionUpdate{
			Title: title, Cadence: in.Cadence, NextExpectedDate: in.NextExpectedDate,
			CardID: in.CardID, CardLast4: last4, IsTrial: in.IsTrial, Explanation: explanation,
		}
		if in.Amount != nil && !in.Amount.Equal(sub.TypicalAmount) {
			if err := s.correctAmount(ctx, sub, *in.Amount, in.CardID, &upd); err != nil {
				return err
			}
		}
		return s.Subs.Update(ctx, userID, id, upd)
	})
	if err != nil {
		return nil, err
	}
	return s.Get(ctx, userID, id)
}

// correctAmount готовит смену суммы: заполняет TypicalAmount/PreviousAmount в upd и пишет запись
// истории corrected на сегодня. Вызывается внутри транзакции Update.
func (s *Service) correctAmount(ctx context.Context, sub *domain.Subscription, amount decimal.Decimal,
	newCardID *uuid.UUID, upd *domain.SubscriptionUpdate) error {

	today := s.today()
	upd.TypicalAmount = &amount

	// previous_amount - сумма до правок за сегодня. Если сегодня уже была правка (corrected),
	// previous_amount уже хранит сумму до неё, и перезаписывать её нельзя.
	sameDay := false
	if existing, err := s.Amounts.GetManualOnDate(ctx, sub.ID, today); err == nil {
		sameDay = existing.Source == domain.SourceCorrected
	} else if !errors.Is(err, domain.ErrNotFound) {
		return err
	}
	if !sameDay {
		old := sub.TypicalAmount
		upd.PreviousAmount = &old
	}

	cardID := sub.CardID
	if newCardID != nil {
		cardID = newCardID
	}
	return s.Amounts.Upsert(ctx, &domain.AmountHistory{
		SubscriptionID: sub.ID, CardID: cardID, Amount: amount, Currency: sub.Currency,
		ChargedAt: today, Source: domain.SourceCorrected,
	})
}

// Delete удаляет подписку пользователя вместе с историей (ON DELETE CASCADE).
func (s *Service) Delete(ctx context.Context, userID, id uuid.UUID) error {
	return s.Subs.Delete(ctx, userID, id)
}
