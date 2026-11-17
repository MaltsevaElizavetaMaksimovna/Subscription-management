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
	FirstSeenDate    *time.Time // по умолчанию: дата записи истории (LastSeenDate либо сегодня)
	LastSeenDate     *time.Time // дата ручной записи истории и last_seen_date; по умолчанию сегодня
	CardID           *uuid.UUID
	CardLast4        *string
	IsTrial          bool
	Explanation      string
	State            domain.State // пусто → active (при слиянии игнорируется: всегда active)
	Title            *string      // название для показа; пусто -> merchant_name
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

// CreateManual добавляет подписку вручную (is_manual = true) и возвращает её вместе с признаком created.
//
// Слияние: если у пользователя уже есть подписка с тем же нормализованным получателем
// (регистр, пробелы, пунктуация и суффиксы вроде .COM не важны) и той же периодичностью, новая не
// создаётся: существующая обновляется данными запроса, получает state = active (previous_state
// очищается), is_manual = true, и возвращается она же (created = false, HTTP 200). Карта в ключ слияния
// не входит. При слиянии: сумма, валюта, next_expected_date, is_trial берутся из запроса; title, карта и
// explanation - только если переданы; если сумма изменилась и previous_amount не передан, прежняя сумма
// записывается в previous_amount; first/last_seen_date только расширяются.
//
// В обоих случаях в историю пишется запись source=manual: на last_seen_date, если она передана,
// иначе на сегодня (UTC). Запись на ту же дату без транзакции заменяется (уникальный индекс).
func (s *Service) CreateManual(ctx context.Context, userID uuid.UUID, in CreateInput) (*Item, bool, error) {
	var v validation.Collector
	name := strings.TrimSpace(in.MerchantName)
	normalized := ""
	switch {
	case name == "":
		v.Add("merchant_name", "обязательное поле")
	case utf8.RuneCountInString(name) > maxMerchantRunes:
		v.Add("merchant_name", "слишком длинное название (максимум 255 символов)")
	default:
		normalized = txdomain.NormalizeMerchantName(name)
		if normalized == "" {
			v.Add("merchant_name", "название должно содержать буквы или цифры")
		}
	}
	var title *string
	if in.Title != nil {
		// Пустой title трактуется как «не задан» (в PATCH пустое значение - ошибка).
		if t := strings.TrimSpace(*in.Title); t != "" {
			if utf8.RuneCountInString(t) > maxMerchantRunes {
				v.Add("title", "слишком длинное название (максимум 255 символов)")
			}
			title = &t
		}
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
	explanation := strings.TrimSpace(in.Explanation)
	validateExplanation(explanation, &v)

	// record - дата записи истории и last_seen_date; first - first_seen_date (по умолчанию = record).
	record := s.today()
	if in.LastSeenDate != nil {
		record = *in.LastSeenDate
	}
	first := record
	if in.FirstSeenDate != nil {
		first = *in.FirstSeenDate
	}
	if first.After(record) {
		v.Add("first_seen_date", "не может быть позже last_seen_date (по умолчанию - сегодня)")
	}
	if err := v.Err(); err != nil {
		return nil, false, err
	}

	var out *domain.Subscription
	created := false
	err := s.Tx.WithTx(ctx, func(ctx context.Context) error {
		last4, err := s.resolveCard(ctx, userID, in.CardID, in.CardLast4)
		if err != nil {
			return err
		}
		var subID uuid.UUID
		cardID := in.CardID
		existing, err := s.Subs.FindByNormalizedMerchant(ctx, userID, normalized, in.Cadence)
		switch {
		case err == nil:
			subID = existing.ID
			if cardID == nil {
				cardID = existing.CardID
			}
			prev := in.PreviousAmount
			if prev == nil && !existing.TypicalAmount.Equal(in.Amount) {
				old := existing.TypicalAmount
				prev = &old
			}
			var expl *string
			if explanation != "" {
				expl = &explanation
			}
			if err := s.Subs.ApplyManual(ctx, userID, subID, domain.ManualMerge{
				Title: title, TypicalAmount: in.Amount, PreviousAmount: prev, Currency: currency,
				NextExpectedDate: in.NextExpectedDate, CardID: in.CardID, CardLast4: last4, IsTrial: in.IsTrial,
				Explanation: expl, FirstSeenDate: first, LastSeenDate: record,
			}); err != nil {
				return err
			}
		case errors.Is(err, domain.ErrNotFound):
			m, err := s.Merchants.GetOrCreateByName(ctx, name)
			if err != nil {
				return err
			}
			sub := &domain.Subscription{
				UserID: userID, CardID: in.CardID, MerchantID: m.ID, State: state, Title: title,
				IsManual: true, IsTrial: in.IsTrial, ConfidenceScore: decimal.NewFromInt(1),
				Cadence: in.Cadence, TypicalAmount: in.Amount, PreviousAmount: in.PreviousAmount,
				Currency: currency, CardLast4: last4,
				NextExpectedDate: in.NextExpectedDate, FirstSeenDate: first, LastSeenDate: record,
				Explanation: explanation,
			}
			if err := s.Subs.Create(ctx, sub); err != nil { // параллельный дубль -> ErrConflict
				return err
			}
			subID = sub.ID
			created = true
		default:
			return err
		}
		if err := s.Amounts.Upsert(ctx, &domain.AmountHistory{
			SubscriptionID: subID, CardID: cardID, Amount: in.Amount, Currency: currency,
			ChargedAt: record, Source: domain.SourceManual,
		}); err != nil {
			return err
		}
		out, err = s.Subs.GetByID(ctx, userID, subID) // с данными мерчанта (JOIN)
		return err
	})
	if err != nil {
		return nil, false, err
	}
	it := s.item(*out)
	return &it, created, nil
}

// ---- история за месяц -----------------------------------------------------

// MaxMonthsAhead - насколько месяцев вперёд можно запрашивать историю.
const MaxMonthsAhead = 12

// MonthHistory - операции активных подписок за месяц для главного экрана (GET /history).
// month - любой день нужного месяца (учитывается только год и месяц); cardID - необязательный фильтр
// по карте (чужая, неизвестная или непривязанная карта - carddomain.ErrNotFound). Месяц дальше чем на
// MaxMonthsAhead вперёд от текущего - ошибка валидации month.
func (s *Service) MonthHistory(ctx context.Context, userID uuid.UUID, month time.Time, cardID *uuid.UUID) (*domain.MonthHistory, error) {
	today := s.today()
	start := time.Date(month.Year(), month.Month(), 1, 0, 0, 0, 0, time.UTC)
	currentStart := time.Date(today.Year(), today.Month(), 1, 0, 0, 0, 0, time.UTC)
	if start.After(currentStart.AddDate(0, MaxMonthsAhead, 0)) {
		return nil, validation.New("month", "не дальше чем на 12 месяцев вперёд")
	}

	cards, err := s.Cards.ListByUser(ctx, userID, false)
	if err != nil {
		return nil, err
	}
	last4 := make(map[uuid.UUID]string, len(cards))
	found := cardID == nil
	for _, c := range cards {
		last4[c.ID] = c.CardNumber
		if cardID != nil && c.ID == *cardID && c.IsLinked {
			found = true
		}
	}
	if !found {
		return nil, carddomain.ErrNotFound
	}

	subs, err := s.listAll(ctx, userID, domain.SubscriptionFilter{States: []domain.State{domain.StateActive}})
	if err != nil {
		return nil, err
	}
	// Запас SkippedGraceDays с обеих сторон: окно ±3 дня вокруг ожидаемых дат на краях месяца.
	end := start.AddDate(0, 1, -1)
	charges, err := s.Amounts.ListChargesByUser(ctx, userID,
		start.AddDate(0, 0, -domain.SkippedGraceDays), end.AddDate(0, 0, domain.SkippedGraceDays))
	if err != nil {
		return nil, err
	}

	h := domain.BuildMonthHistory(subs, charges, start, today, cardID)
	for i := range h.Items {
		if id := h.Items[i].CardID; id != nil {
			if n, ok := last4[*id]; ok {
				h.Items[i].CardLast4 = n
			}
		}
	}
	return &h, nil
}

// listAll выбирает все подписки по фильтру постранично (репозиторий отдаёт не больше 200 за запрос).
func (s *Service) listAll(ctx context.Context, userID uuid.UUID, f domain.SubscriptionFilter) ([]domain.Subscription, error) {
	const page = 200
	f.Limit = page
	var out []domain.Subscription
	for f.Offset = 0; ; f.Offset += page {
		batch, err := s.Subs.List(ctx, userID, f)
		if err != nil {
			return nil, err
		}
		out = append(out, batch...)
		if len(batch) < page {
			return out, nil
		}
	}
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
