// Package usecase модуля detection: запуск поиска подписок и сохранение его результата.
//
// Поиск асинхронный: Start создаёт запись запуска (queued) и ставит её в очередь, фоновые воркеры
// (Service.Run) забирают запуски, читают операции пользователя, вызывают чистый детектор
// (subscriptions/detector) и записывают найденное в подписки и историю сумм.
package usecase

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sort"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	authdomain "subscriptions_analyze/internal/auth/domain"
	carddomain "subscriptions_analyze/internal/cards/domain"
	"subscriptions_analyze/internal/detection/domain"
	notifdomain "subscriptions_analyze/internal/notifications/domain"
	"subscriptions_analyze/internal/platform/clock"
	"subscriptions_analyze/internal/subscriptions/detector"
	subdomain "subscriptions_analyze/internal/subscriptions/domain"
	txdomain "subscriptions_analyze/internal/transactions/domain"
)

// Тексты ошибок запуска показываются клиенту: без технических подробностей.
const (
	errMsgInterrupted = "Поиск был прерван, запустите его ещё раз"
	errMsgTimeout     = "Поиск занял слишком много времени, попробуйте ещё раз"
	errMsgInternal    = "Не удалось выполнить поиск, попробуйте ещё раз"
)

// TxRunner выполняет fn в одной транзакции БД.
type TxRunner interface {
	WithTx(ctx context.Context, fn func(ctx context.Context) error) error
}

// Config - параметры запуска.
type Config struct {
	// MinInterval - минимальный интервал между запусками одного пользователя.
	MinInterval time.Duration
	// Workers - сколько запусков обрабатывается одновременно (в этом процессе).
	Workers int
	// QueueSize - размер очереди; при переполнении Start отвечает «сервис занят».
	QueueSize int
	// JobTimeout - предел времени одного запуска.
	JobTimeout time.Duration
}

// DefaultConfig - значения по умолчанию: раз в минуту, 2 воркера, очередь на 64, до 2 минут на запуск.
func DefaultConfig() Config {
	return Config{MinInterval: time.Minute, Workers: 2, QueueSize: 64, JobTimeout: 2 * time.Minute}
}

// Notifier отправляет push-уведомления (реализует notifications/usecase.Dispatcher). Вызывается после
// фиксации результата поиска; его ошибки не влияют на статус запуска.
type Notifier interface {
	Notify(ctx context.Context, ev notifdomain.Event) error
}

// Deps - зависимости сервиса.
type Deps struct {
	Tx           TxRunner
	Runs         domain.RunRepository
	Transactions txdomain.TransactionRepository
	Cards        carddomain.CardRepository
	Merchants    txdomain.MerchantRepository
	Subs         subdomain.SubscriptionRepository
	Amounts      subdomain.AmountHistoryRepository
	// Notifier - необязательная отправка push о находках и росте цены (после завершения поиска). nil - не отправлять.
	Notifier Notifier
	Clock    clock.Clock
	Log      *slog.Logger
	Config   Config
}

// Service - сценарии поиска подписок.
type Service struct {
	Deps
	queue chan uuid.UUID
}

// NewService создаёт сервис. Нулевые поля Config заменяются значениями по умолчанию.
func NewService(d Deps) *Service {
	def := DefaultConfig()
	if d.Config.MinInterval <= 0 {
		d.Config.MinInterval = def.MinInterval
	}
	if d.Config.Workers <= 0 {
		d.Config.Workers = def.Workers
	}
	if d.Config.QueueSize <= 0 {
		d.Config.QueueSize = def.QueueSize
	}
	if d.Config.JobTimeout <= 0 {
		d.Config.JobTimeout = def.JobTimeout
	}
	if d.Log == nil {
		d.Log = slog.Default()
	}
	return &Service{Deps: d, queue: make(chan uuid.UUID, d.Config.QueueSize)}
}

func (s *Service) today() time.Time { return s.Clock.Now().UTC().Truncate(24 * time.Hour) }

// StartInput - параметры запуска поиска.
type StartInput struct {
	UserID uuid.UUID
	// CardID - искать только подписки, в которых есть списания с этой карты (карта своя и привязана).
	CardID *uuid.UUID
	// SkipRateLimit отключает лимит «раз в минуту»: для автоматического запуска при привязке карты.
	SkipRateLimit bool
}

// Start начинает поиск. Если у пользователя уже идёт поиск, возвращает его (created=false).
// Иначе, если с прошлого запуска прошло меньше MinInterval, - RateLimitedError (429).
func (s *Service) Start(ctx context.Context, in StartInput) (run *domain.Run, created bool, err error) {
	if in.CardID != nil {
		c, err := s.Cards.GetByID(ctx, in.UserID, *in.CardID)
		if err != nil {
			return nil, false, err
		}
		if !c.IsActive || !c.IsLinked {
			return nil, false, carddomain.ErrNotFound // как чужая
		}
	}

	active, err := s.Runs.GetActive(ctx, in.UserID)
	switch {
	case err == nil:
		return active, false, nil
	case !errors.Is(err, domain.ErrNotFound):
		return nil, false, err
	}

	now := s.Clock.Now().UTC()
	if !in.SkipRateLimit {
		last, err := s.Runs.GetLatest(ctx, in.UserID)
		switch {
		case err == nil:
			if wait := s.Config.MinInterval - now.Sub(last.StartedAt); wait > 0 {
				return nil, false, &authdomain.RateLimitedError{RetryAfter: wait}
			}
		case !errors.Is(err, domain.ErrNotFound):
			return nil, false, err
		}
	}

	run = &domain.Run{ID: uuid.New(), UserID: in.UserID, CardID: in.CardID, StartedAt: now}
	ok, err := s.Runs.CreateIfNoActive(ctx, run)
	if err != nil {
		return nil, false, err
	}
	if !ok { // параллельный запрос успел раньше
		active, err := s.Runs.GetActive(ctx, in.UserID)
		return active, false, err
	}
	run.Status = domain.StatusQueued

	select {
	case s.queue <- run.ID:
		return run, true, nil
	default:
		s.failRun(run.ID, errMsgInterrupted)
		return nil, false, &authdomain.BusyError{RetryAfter: 30 * time.Second}
	}
}

// StartForCard запускает поиск после привязки карты: без лимита «раз в минуту».
// Если поиск уже идёт, возвращает текущий запуск.
func (s *Service) StartForCard(ctx context.Context, userID, cardID uuid.UUID) (*domain.Run, error) {
	run, _, err := s.Start(ctx, StartInput{UserID: userID, CardID: &cardID, SkipRateLimit: true})
	return run, err
}

// Status возвращает последний запуск пользователя; nil, если запусков ещё не было.
func (s *Service) Status(ctx context.Context, userID uuid.UUID) (*domain.Run, error) {
	run, err := s.Runs.GetLatest(ctx, userID)
	if errors.Is(err, domain.ErrNotFound) {
		return nil, nil
	}
	return run, err
}

// RecoverStale помечает failed все запуски, оставшиеся активными от прошлого процесса.
// Вызывается один раз при старте, до Run. Предполагается один экземпляр сервиса: очередь живёт в памяти.
func (s *Service) RecoverStale(ctx context.Context) (int64, error) {
	return s.Runs.FailAllActive(ctx, errMsgInterrupted, s.Clock.Now().UTC())
}

// Run запускает воркеры и блокируется до отмены ctx.
func (s *Service) Run(ctx context.Context) {
	var wg sync.WaitGroup
	for i := 0; i < s.Config.Workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				select {
				case <-ctx.Done():
					return
				case id := <-s.queue:
					s.execute(ctx, id)
				}
			}
		}()
	}
	wg.Wait()
}

// execute обрабатывает один запуск; паника и ошибки превращаются в failed.
func (s *Service) execute(parent context.Context, id uuid.UUID) {
	ctx, cancel := context.WithTimeout(parent, s.Config.JobTimeout)
	defer cancel()
	defer func() {
		if p := recover(); p != nil {
			s.Log.Error("detection run panicked", "run_id", id, "panic", p)
			s.failRun(id, errMsgInternal)
		}
	}()

	run, err := s.Runs.Claim(ctx, id)
	if err != nil {
		if !errors.Is(err, domain.ErrNotFound) { // ErrNotFound - уже сброшен или обработан
			s.Log.Error("detection claim failed", "run_id", id, "error", err)
			s.failRun(id, errMsgInternal)
		}
		return
	}
	found, events, err := s.process(ctx, run)
	if err != nil {
		s.Log.Error("detection run failed", "run_id", id, "user_id", run.UserID, "error", err)
		switch {
		case errors.Is(ctx.Err(), context.DeadlineExceeded):
			s.failRun(id, errMsgTimeout)
		case parent.Err() != nil:
			s.failRun(id, errMsgInterrupted)
		default:
			s.failRun(id, errMsgInternal)
		}
		return
	}
	s.Log.Info("detection run done", "run_id", id, "user_id", run.UserID, "found", found)
	s.notify(ctx, events)
}

// failRun фиксирует ошибку отдельным контекстом: основной мог быть отменён.
func (s *Service) failRun(id uuid.UUID, msg string) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := s.Runs.Fail(ctx, id, msg, s.Clock.Now().UTC()); err != nil && !errors.Is(err, domain.ErrNotFound) {
		s.Log.Error("detection: cannot mark run failed", "run_id", id, "error", err)
	}
}

// Process выполняет запуск синхронно (для тестов и ручных вызовов): запуск должен быть queued.
func (s *Service) Process(ctx context.Context, id uuid.UUID) (int, error) {
	run, err := s.Runs.Claim(ctx, id)
	if err != nil {
		return 0, err
	}
	found, events, err := s.process(ctx, run)
	if err == nil {
		s.notify(ctx, events)
	}
	return found, err
}

// notify отправляет push после коммита. Контекст отвязан от отмены (остановка сервера не должна обрывать
// отправку на полуслове), но ограничен по времени; ошибки только логируются.
func (s *Service) notify(ctx context.Context, events []notifdomain.Event) {
	if s.Notifier == nil || len(events) == 0 {
		return
	}
	nctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 20*time.Second)
	defer cancel()
	for _, ev := range events {
		if err := s.Notifier.Notify(nctx, ev); err != nil {
			s.Log.Error("detection: push failed", "type", ev.Type, "user_id", ev.UserID, "error", err)
		}
	}
}

// process читает операции, ищет подписки, сохраняет результат и закрывает запуск - всё в одной транзакции.
func (s *Service) process(ctx context.Context, run *domain.Run) (int, []notifdomain.Event, error) {
	found := 0
	var events []notifdomain.Event
	err := s.Tx.WithTx(ctx, func(ctx context.Context) error {
		cards, err := s.Cards.ListByUser(ctx, run.UserID, true)
		if err != nil {
			return fmt.Errorf("list cards: %w", err)
		}
		eligible := make(map[uuid.UUID]carddomain.Card, len(cards))
		for _, c := range cards {
			if c.IsLinked && c.IsActive { // операции непривязанных и удалённых карт не анализируются
				eligible[c.ID] = c
			}
		}
		all, err := s.Transactions.ListByUser(ctx, run.UserID)
		if err != nil {
			return fmt.Errorf("list transactions: %w", err)
		}
		txs := make([]txdomain.Transaction, 0, len(all))
		for _, t := range all {
			if _, ok := eligible[t.CardID]; ok {
				txs = append(txs, t)
			}
		}

		cands := detector.Detect(txs, detector.DefaultConfig(s.today()))
		if run.CardID != nil {
			cands = onlyWithCard(cands, *run.CardID)
		}
		if found, events, err = s.save(ctx, run, cands, eligible); err != nil {
			return err
		}
		return s.Runs.Finish(ctx, run.ID, found, s.Clock.Now().UTC())
	})
	if err != nil {
		return found, nil, err
	}
	return found, events, nil
}

// onlyWithCard оставляет кандидатов, у которых есть списание с карты cardID. Детектор при этом
// видит операции всех привязанных карт: так сумма, даты и периодичность считаются по полной картине.
func onlyWithCard(cands []detector.Candidate, cardID uuid.UUID) []detector.Candidate {
	out := cands[:0:0]
	for _, c := range cands {
		for _, ch := range c.Charges {
			if ch.CardID == cardID {
				out = append(out, c)
				break
			}
		}
	}
	return out
}

// save записывает кандидатов и возвращает число новых подписок (state = pending).
//
//   - Подписка ищется среди существующих по нормализованным названиям всех написаний кандидата и
//     периодичности (так «NETFLIX.COM» из ручного добавления и «Netflix Amsterdam» из операций - одна подписка).
//   - Найденная подписка обновляется (сумма, даты, confidence, карта); state, previous_state, title и
//     is_manual не меняются, rejected не возвращается. Ручные подписки не затрагиваются совсем.
//   - Тестовые списания пробного периода в историю сумм не пишутся: они искажают расходы и разброс сумм.
func (s *Service) save(ctx context.Context, run *domain.Run, cands []detector.Candidate, cards map[uuid.UUID]carddomain.Card) (int, []notifdomain.Event, error) {
	userID := run.UserID
	found := 0
	var newSubs []subdomain.Subscription
	var events []notifdomain.Event
	day := s.today()
	for _, c := range cands {
		existing, err := s.findExisting(ctx, userID, c)
		if err != nil {
			return 0, nil, err
		}
		if existing != nil && existing.IsManual {
			continue
		}

		sub := &subdomain.Subscription{
			UserID: userID, State: subdomain.StatePending, IsTrial: c.IsTrial,
			ConfidenceScore: decimal.NewFromFloat(c.Confidence).Round(3), Cadence: c.Cadence,
			TypicalAmount: c.Amount.Round(2), Currency: c.Currency,
			NextExpectedDate: c.NextExpected, FirstSeenDate: c.FirstSeen, LastSeenDate: c.LastSeen,
			Explanation: c.Explanation,
		}
		if c.PreviousAmount != nil && c.PreviousAmount.Round(2).Sign() > 0 {
			p := c.PreviousAmount.Round(2)
			sub.PreviousAmount = &p
		}
		if card, ok := cards[c.CardID]; ok {
			id, last4 := card.ID, card.CardNumber
			sub.CardID, sub.CardLast4 = &id, &last4
		}
		if existing != nil {
			sub.MerchantID = existing.MerchantID
		} else {
			m, err := s.Merchants.GetOrCreateByName(ctx, c.MerchantName)
			if err != nil {
				return 0, nil, fmt.Errorf("merchant %q: %w", c.MerchantName, err)
			}
			sub.MerchantID = m.ID
		}
		if err := s.Subs.Upsert(ctx, sub); err != nil {
			return 0, nil, fmt.Errorf("upsert subscription %q: %w", c.MerchantName, err)
		}
		if existing == nil && !sub.IsManual && sub.State == subdomain.StatePending {
			found++
			sub.MerchantName = c.MerchantName
			newSubs = append(newSubs, *sub)
		}
		if ev, ok := priceIncrease(existing, sub, c, day); ok {
			events = append(events, ev)
		}

		for _, ch := range c.Charges {
			if ch.TrialProbe {
				continue
			}
			txID, cardID := ch.TransactionID, ch.CardID
			h := &subdomain.AmountHistory{
				SubscriptionID: sub.ID, TransactionID: &txID, CardID: &cardID,
				Amount: ch.Amount, Currency: ch.Currency, ChargedAt: ch.Date, Source: subdomain.SourceDetected,
			}
			if err := s.Amounts.Upsert(ctx, h); err != nil {
				return 0, nil, fmt.Errorf("history %q: %w", c.MerchantName, err)
			}
		}
	}
	if ev, ok := notifdomain.NewFindingEvent(userID, run.ID, newSubs, day); ok {
		events = append(events, ev)
	}
	return found, events, nil
}

// priceIncrease - событие роста цены: только у подтверждённой подписки, когда детектор увидел ступень роста
// (PreviousAmount) и новая цена заметно (на 1% и больше) выше сохранённой. Условие по детектору защищает от
// ложных уведомлений из-за дрейфа «типичной суммы» между запусками; следующий запуск с той же ценой события
// не даст: сохранённая сумма уже равна новой.
func priceIncrease(existing, updated *subdomain.Subscription, c detector.Candidate, day time.Time) (notifdomain.Event, bool) {
	if existing == nil || existing.State != subdomain.StateActive || c.PreviousAmount == nil ||
		existing.Currency != updated.Currency {
		return notifdomain.Event{}, false
	}
	old := existing.TypicalAmount
	if old.Sign() <= 0 || updated.TypicalAmount.LessThan(old.Mul(decimal.RequireFromString("1.01"))) {
		return notifdomain.Event{}, false
	}
	named := *updated
	named.ID, named.Title, named.MerchantName = existing.ID, existing.Title, existing.MerchantName
	if named.MerchantName == "" { // существующая подписка прочитана без JOIN с получателем
		named.MerchantName = c.MerchantName
	}
	return notifdomain.PriceIncreaseEvent(named, old, day), true
}

// findExisting ищет подписку пользователя по нормализованным названиям кандидата (в стабильном порядке).
func (s *Service) findExisting(ctx context.Context, userID uuid.UUID, c detector.Candidate) (*subdomain.Subscription, error) {
	seen := map[string]bool{}
	var keys []string
	for _, n := range append([]string{c.MerchantName}, c.MerchantNames...) {
		k := txdomain.NormalizeMerchantName(n)
		if k != "" && !seen[k] {
			seen[k] = true
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)
	for _, k := range keys {
		sub, err := s.Subs.FindByNormalizedMerchant(ctx, userID, k, c.Cadence)
		switch {
		case err == nil:
			return sub, nil
		case !errors.Is(err, subdomain.ErrNotFound):
			return nil, err
		}
	}
	return nil, nil
}
