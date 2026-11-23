package datagenerator

import (
	"context"
	"math/rand/v2"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	carddomain "subscriptions_analyze/internal/cards/domain"
	carduse "subscriptions_analyze/internal/cards/usecase"
	"subscriptions_analyze/internal/platform/clock"
	"subscriptions_analyze/internal/platform/validation"
	subdomain "subscriptions_analyze/internal/subscriptions/domain"
	txdomain "subscriptions_analyze/internal/transactions/domain"
)

const (
	// MaxSyntheticCards — предел синтетических карт на пользователя.
	MaxSyntheticCards = 5

	defaultMonths = 12
	minMonths     = 6
	maxMonths     = 36
	maxCardIDs    = 20
	batchSize     = 2000
)

// TxRunner выполняет fn в одной транзакции БД.
type TxRunner interface {
	WithTx(ctx context.Context, fn func(ctx context.Context) error) error
}

// Service — генерация синтетических карт и истории для ТЕКУЩЕГО пользователя.
// userID всегда приходит от вызывающего (из JWT); чужие данные сервис не затрагивает.
type Service struct {
	Tx           TxRunner
	Cards        carddomain.CardRepository
	Merchants    txdomain.MerchantRepository
	Transactions txdomain.TransactionRepository
	Clock        clock.Clock
}

func (s *Service) today() time.Time { return s.Clock.Now().UTC().Truncate(24 * time.Hour) }

func newSeed(p *int64) int64 {
	if p != nil {
		return *p
	}
	return int64(rand.Uint64() >> 1)
}

// ---- карты ----------------------------------------------------------------

type CardsInput struct {
	Count *int   // 1..5; по умолчанию случайно 1–3
	Seed  *int64 // воспроизводимость содержимого
}

type CardsResult struct {
	Seed  int64
	Cards []carddomain.Card
}

// GenerateCards создаёт синтетические карты (is_synthetic = true).
func (s *Service) GenerateCards(ctx context.Context, userID uuid.UUID, in CardsInput) (*CardsResult, error) {
	if in.Count != nil && (*in.Count < 1 || *in.Count > MaxSyntheticCards) {
		return nil, validation.New("count", "допустимо от 1 до 5")
	}
	seed := newSeed(in.Seed)
	var res CardsResult
	res.Seed = seed
	err := s.Tx.WithTx(ctx, func(ctx context.Context) error {
		cards, err := s.createCards(ctx, userID, in.Count, seed, true)
		res.Cards = cards
		return err
	})
	if err != nil {
		return nil, err
	}
	return &res, nil
}

// createCards создаёт count синтетических карт (nil — случайно 1–3, но не больше свободного лимита).
// linked=false - карты «доступны для привязки»: без флага по умолчанию, видны только в GET /cards/available.
func (s *Service) createCards(ctx context.Context, userID uuid.UUID, count *int, seed int64, linked bool) ([]carddomain.Card, error) {
	existing, err := s.Cards.ListByUser(ctx, userID, false)
	if err != nil {
		return nil, err
	}
	synthetic, hasDefault := 0, false
	digits, names := map[string]bool{}, map[string]bool{}
	for _, c := range existing {
		if c.IsSynthetic {
			synthetic++
		}
		if c.IsActive && c.IsDefault {
			hasDefault = true
		}
		digits[c.CardNumber] = true
		if c.CardName != nil {
			names[*c.CardName] = true
		}
	}
	free := min(MaxSyntheticCards-synthetic, carduse.MaxCardsPerUser-len(existing))
	if free <= 0 {
		return nil, validation.New("count", "достигнут лимит синтетических карт (5) — удалите их через DELETE /synthetic/reset")
	}

	rng := newCardRNG(seed, 7)
	n := 0
	switch {
	case count == nil:
		n = min(intIn(rng, cardsPerUserMin, cardsPerUserMax), free)
	case *count > free:
		return nil, validation.New("count", "можно создать ещё не более "+strconv.Itoa(free)+" синтетических карт")
	default:
		n = *count
	}

	cards := GenerateCardsExcluding(rng, userID, n, digits, names)
	for i := range cards {
		cards[i].ID = uuid.New() // seed определяет содержимое, но не идентификаторы
		cards[i].IsLinked = linked
		cards[i].IsDefault = linked && !hasDefault && i == 0
		if err := s.Cards.Create(ctx, &cards[i]); err != nil {
			return nil, err
		}
	}
	return cards, nil
}

// resolveCards: явные card_ids (только свои активные) → иначе все активные карты → иначе новые синтетические.
func (s *Service) resolveCards(ctx context.Context, userID uuid.UUID, ids []uuid.UUID, seed int64) (used, created []carddomain.Card, err error) {
	if len(ids) > 0 {
		seen := map[uuid.UUID]bool{}
		for _, id := range ids {
			if seen[id] {
				continue
			}
			seen[id] = true
			c, err := s.Cards.GetByID(ctx, userID, id) // чужая карта → carddomain.ErrNotFound
			if err != nil {
				return nil, nil, err
			}
			if !c.IsActive {
				return nil, nil, validation.New("card_ids", "карта "+id.String()+" деактивирована")
			}
			used = append(used, *c)
		}
		return used, nil, nil
	}
	active, err := s.Cards.ListLinked(ctx, userID, true) // непривязанные карты без явного card_ids не трогаем
	if err != nil {
		return nil, nil, err
	}
	if len(active) > 0 {
		return active, nil, nil
	}
	created, err = s.createCards(ctx, userID, nil, seed, true)
	return created, created, err
}

// ---- история --------------------------------------------------------------

type HistoryInput struct {
	Months    *int       // 6..36 (по умолчанию 12); период заканчивается сегодня
	From, To  *time.Time // альтернатива Months: оба или ни одного
	Scenarios []string   // алиасы или точные имена; пусто — случайный набор
	CardIDs   []uuid.UUID
	Seed      *int64
}

type HistoryResult struct {
	Seed                int64
	From, To            time.Time
	CardsUsed           []uuid.UUID
	CardsCreated        []carddomain.Card
	TransactionsCreated int
	Scenarios           []ScenarioResult
	Skipped             []string
}

// GenerateHistory создаёт историю для всех карт пользователя либо для указанных card_ids.
func (s *Service) GenerateHistory(ctx context.Context, userID uuid.UUID, in HistoryInput) (*HistoryResult, error) {
	from, to, err := s.period(in)
	if err != nil {
		return nil, err
	}
	if len(in.CardIDs) > maxCardIDs {
		return nil, validation.New("card_ids", "не более 20 карт за запрос")
	}
	seed := newSeed(in.Seed)

	var res *HistoryResult
	err = s.Tx.WithTx(ctx, func(ctx context.Context) error {
		cards, created, err := s.resolveCards(ctx, userID, in.CardIDs, seed)
		if err != nil {
			return err
		}
		existing, err := s.Transactions.MerchantNamesByUser(ctx, userID)
		if err != nil {
			return err
		}
		h, err := GenerateHistory(HistoryParams{UserID: userID, Seed: seed, From: from, To: to,
			Cards: cards, Scenarios: in.Scenarios, UsedMerchants: existing})
		if err != nil {
			return err
		}
		n, err := s.persist(ctx, h.Transactions)
		if err != nil {
			return err
		}
		res = &HistoryResult{Seed: seed, From: from, To: to, CardsCreated: created,
			TransactionsCreated: n, Scenarios: h.Scenarios, Skipped: h.Skipped}
		for _, c := range cards {
			res.CardsUsed = append(res.CardsUsed, c.ID)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return res, nil
}

func (s *Service) period(in HistoryInput) (from, to time.Time, err error) {
	today := s.today()
	switch {
	case in.From != nil || in.To != nil:
		if in.Months != nil {
			return from, to, validation.New("months", "нельзя указывать одновременно months и from/to")
		}
		if in.From == nil || in.To == nil {
			return from, to, validation.New("from", "укажите и from, и to")
		}
		from, to = in.From.UTC().Truncate(24*time.Hour), in.To.UTC().Truncate(24*time.Hour)
	default:
		m := defaultMonths
		if in.Months != nil {
			m = *in.Months
		}
		if m < minMonths || m > maxMonths {
			return from, to, validation.New("months", "допустимо от 6 до 36")
		}
		from, to = today.AddDate(0, -m, 0), today
	}
	if to.After(today) {
		return from, to, validation.New("to", "дата окончания не может быть в будущем")
	}
	return from, to, nil
}

// ---- одна подписка ----------------------------------------------------------

type SubscriptionInput struct {
	Scenario     string  // алиас или точное имя сценария
	Cadence      string  // weekly | monthly | yearly
	MerchantName *string // свой получатель
	Amount       *decimal.Decimal
	CardID       *uuid.UUID // по умолчанию — карта по умолчанию / первая активная / новая синтетическая
	From, To     *time.Time // по умолчанию: последние 12 месяцев (для yearly — 36)
	Seed         *int64
}

type SubscriptionResult struct {
	Seed                int64
	From, To            time.Time
	CardID              uuid.UUID
	CardsCreated        []carddomain.Card
	TransactionsCreated int
	Scenario            ScenarioResult
}

// GenerateSubscription создаёт историю одной подписки по параметрам периодичности и диапазону дат.
func (s *Service) GenerateSubscription(ctx context.Context, userID uuid.UUID, in SubscriptionInput) (*SubscriptionResult, error) {
	today := s.today()
	cadence := subdomain.Cadence(in.Cadence)
	if in.Cadence != "" && cadence != subdomain.CadenceWeekly && cadence != subdomain.CadenceMonthly && cadence != subdomain.CadenceYearly {
		return nil, validation.New("cadence", "допустимые значения: weekly, monthly, yearly")
	}
	if (in.From == nil) != (in.To == nil) {
		return nil, validation.New("from", "укажите и from, и to")
	}
	var from, to time.Time
	if in.From != nil {
		from, to = in.From.UTC().Truncate(24*time.Hour), in.To.UTC().Truncate(24*time.Hour)
	} else {
		years := 1
		if cadence == subdomain.CadenceYearly || in.Scenario == "yearly_sub" || in.Scenario == string(KindYearly) {
			years = 3
		}
		from, to = today.AddDate(-years, 0, 0), today
	}
	if to.After(today) {
		return nil, validation.New("to", "дата окончания не может быть в будущем")
	}
	seed := newSeed(in.Seed)
	name := ""
	if in.MerchantName != nil {
		name = *in.MerchantName
	}

	var res *SubscriptionResult
	err := s.Tx.WithTx(ctx, func(ctx context.Context) error {
		card, created, err := s.pickCard(ctx, userID, in.CardID, seed)
		if err != nil {
			return err
		}
		existing, err := s.Transactions.MerchantNamesByUser(ctx, userID)
		if err != nil {
			return err
		}
		h, err := GenerateSubscription(SubscriptionParams{
			UserID: userID, Seed: seed, From: from, To: to, Card: card, Scenario: in.Scenario, Cadence: cadence,
			MerchantName: name, Amount: in.Amount, UsedMerchants: existing,
		})
		if err != nil {
			return err
		}
		n, err := s.persist(ctx, h.Transactions)
		if err != nil {
			return err
		}
		res = &SubscriptionResult{Seed: seed, From: from, To: to, CardID: card.ID, CardsCreated: created,
			TransactionsCreated: n, Scenario: h.Scenarios[0]}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return res, nil
}

func (s *Service) pickCard(ctx context.Context, userID uuid.UUID, id *uuid.UUID, seed int64) (card carddomain.Card, created []carddomain.Card, err error) {
	if id != nil {
		cards, _, err := s.resolveCards(ctx, userID, []uuid.UUID{*id}, seed)
		if err != nil {
			return card, nil, err
		}
		return cards[0], nil, nil
	}
	active, err := s.Cards.ListLinked(ctx, userID, true) // карта по умолчанию идёт первой
	if err != nil {
		return card, nil, err
	}
	if len(active) > 0 {
		return active[0], nil, nil
	}
	one := 1
	created, err = s.createCards(ctx, userID, &one, seed, true)
	if err != nil {
		return card, nil, err
	}
	return created[0], created, nil
}

// ---- сброс ---------------------------------------------------------------

type ResetResult struct {
	DeletedCards        int64
	DeletedTransactions int64
}

// Reset удаляет синтетические операции и синтетические карты (без операций) пользователя.
// Данные, добавленные вручную (is_synthetic = false), не затрагиваются.
func (s *Service) Reset(ctx context.Context, userID uuid.UUID) (*ResetResult, error) {
	var res ResetResult
	err := s.Tx.WithTx(ctx, func(ctx context.Context) error {
		n, err := s.Transactions.DeleteSyntheticByUser(ctx, userID)
		if err != nil {
			return err
		}
		c, err := s.Cards.DeleteSyntheticByUser(ctx, userID)
		if err != nil {
			return err
		}
		res = ResetResult{DeletedCards: c, DeletedTransactions: n}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &res, nil
}

// ---- запись --------------------------------------------------------------

func (s *Service) persist(ctx context.Context, txs []txdomain.Transaction) (int, error) {
	ids := map[string]uuid.UUID{}
	for i := range txs {
		name := txs[i].MerchantName
		id, ok := ids[name]
		if !ok {
			m, err := s.Merchants.GetOrCreateByName(ctx, name)
			if err != nil {
				return 0, err
			}
			id = m.ID
			ids[name] = id
		}
		txs[i].MerchantID = id
	}
	for start := 0; start < len(txs); start += batchSize {
		if err := s.Transactions.CreateBatch(ctx, txs[start:min(start+batchSize, len(txs))]); err != nil {
			return 0, err
		}
	}
	return len(txs), nil
}

// ---- первичная выдача данных новому пользователю ------------------------------

const (
	// ProvisionMonths - глубина истории, которую получает новый пользователь.
	ProvisionMonths = 18
	// provisionCardsMin/Max - сколько «доступных» карт получает новый пользователь.
	provisionCardsMin = 2
	provisionCardsMax = 3
)

// Provision готовит нового пользователя: 2-3 непривязанные синтетические карты и историю их операций за
// ProvisionMonths месяцев. Карты видны в GET /cards/available; подписки ищутся только после привязки.
// Вызывается внутри транзакции регистрации (вложенный WithTx переиспользует её).
func (s *Service) Provision(ctx context.Context, userID uuid.UUID) error {
	return s.provision(ctx, userID, newSeed(nil))
}

func (s *Service) provision(ctx context.Context, userID uuid.UUID, seed int64) error {
	today := s.today()
	n := provisionCardsMin + rand.IntN(provisionCardsMax-provisionCardsMin+1)
	return s.Tx.WithTx(ctx, func(ctx context.Context) error {
		cards, err := s.createCards(ctx, userID, &n, seed, false)
		if err != nil {
			return err
		}
		h, err := GenerateHistory(HistoryParams{
			UserID: userID, Seed: seed, From: today.AddDate(0, -ProvisionMonths, 0), To: today, Cards: cards,
		})
		if err != nil {
			return err
		}
		_, err = s.persist(ctx, h.Transactions)
		return err
	})
}
