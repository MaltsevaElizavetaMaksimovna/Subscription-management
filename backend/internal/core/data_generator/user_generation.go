package datagenerator

import (
	"fmt"
	"math/rand/v2"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	carddomain "subscriptions_analyze/internal/cards/domain"
	"subscriptions_analyze/internal/platform/validation"
	subdomain "subscriptions_analyze/internal/subscriptions/domain"
	txdomain "subscriptions_analyze/internal/transactions/domain"
)

const (
	// MinHistoryDays — минимальный период генерации истории (чтобы поместились месячные и годовые сценарии).
	MinHistoryDays = 180
	// MaxHistoryDays — максимальный период (36 месяцев).
	MaxHistoryDays = 1100
	// MaxScenariosPerRequest — предел числа сценариев в одном запросе.
	MaxScenariosPerRequest = 30

	historySalt uint64 = 0xD1B54A32D192ED03
)

// scenarioAliases — понятные клиенту названия групп сценариев. Конкретный сценарий группы
// выбирается детерминированно по seed. Допустимы и точные имена сценариев (MONTHLY_FIXED, ...).
var scenarioAliases = map[string][]ScenarioKind{
	"monthly_sub":     concat(kindsMonthlySub, kindsNameVariation),
	"weekly_sub":      kindsWeekly,
	"yearly_sub":      kindsYearly,
	"trial":           kindsTrial,
	"utility":         kindsUtilities,
	"rent":            kindsRent,
	"transfer":        {KindNegIrregular},
	"one_time":        {KindNegRandomPurchases},
	"price_increase":  {KindMonthlyPriceChange},
	"missed_payment":  {KindMonthlyMissedPayment},
	"refund":          {KindSmallChargeRefundOnly},
	"variable_weekly": kindsWeeklyBuy,
}

// ScenarioAliases возвращает алиасы групп сценариев (для документации API).
func ScenarioAliases() map[string][]ScenarioKind {
	out := make(map[string][]ScenarioKind, len(scenarioAliases))
	for k, v := range scenarioAliases {
		out[k] = append([]ScenarioKind(nil), v...)
	}
	return out
}

// AliasNames — отсортированные имена алиасов.
func AliasNames() []string {
	names := make([]string, 0, len(scenarioAliases))
	for k := range scenarioAliases {
		names = append(names, k)
	}
	sort.Strings(names)
	return names
}

// resolveScenario превращает алиас или точное имя сценария в ScenarioKind.
func resolveScenario(name string, rng *rand.Rand, byKind map[ScenarioKind]scenarioDef) (ScenarioKind, error) {
	n := strings.TrimSpace(name)
	if group, ok := scenarioAliases[strings.ToLower(n)]; ok {
		return group[rng.IntN(len(group))], nil
	}
	if _, ok := byKind[ScenarioKind(strings.ToUpper(n))]; ok {
		return ScenarioKind(strings.ToUpper(n)), nil
	}
	return "", validation.New("scenarios", fmt.Sprintf("неизвестный сценарий %q (список — GET /synthetic/scenarios)", name))
}

// ScenarioResult — краткий итог одного сгенерированного сценария (с ground truth).
type ScenarioResult struct {
	Scenario     ScenarioKind      `json:"scenario"`
	Description  string            `json:"description"`
	Merchant     string            `json:"merchant"`
	CardID       uuid.UUID         `json:"card_id"`
	Transactions int               `json:"transactions"`
	Subscription SubscriptionTruth `json:"subscription"`
	Trial        *TrialTruth       `json:"trial,omitempty"`
	Events       []TruthEvent      `json:"events,omitempty"`
}

func toResult(e TruthEntry) ScenarioResult {
	return ScenarioResult{
		Scenario: e.Scenario, Description: e.Description, Merchant: e.Merchant, CardID: e.CardID,
		Transactions: len(e.TransactionIDs), Subscription: e.Subscription, Trial: e.Trial, Events: e.Events,
	}
}

// History — результат генерации для одного пользователя. Транзакции без MerchantID (имя — в MerchantName).
type History struct {
	Transactions []txdomain.Transaction
	Scenarios    []ScenarioResult
	Skipped      []string
}

// apiConfig — конфигурация генерации для одного пользователя в заданном периоде.
func apiConfig(seed int64, from, to time.Time) Config {
	c := SmallConfig(seed)
	c.StartDate, c.EndDate, c.Users = from.UTC().Truncate(24*time.Hour), to.UTC().Truncate(24*time.Hour), 1
	return c
}

func newGenerator(cfg Config) *generator {
	defs := scenarioDefs()
	byKind := make(map[ScenarioKind]scenarioDef, len(defs))
	for _, d := range defs {
		byKind[d.Kind] = d
	}
	return &generator{cfg: cfg, catalog: DefaultCatalog(), defs: defs, byKind: byKind}
}

// randomIDs — источник UUID, не зависящий от seed: повторная генерация с тем же seed даёт тот же
// ПО СОДЕРЖАНИЮ набор операций, но с новыми идентификаторами (нет конфликтов PK).
func randomIDs() randReader {
	return randReader{rand.New(rand.NewPCG(rand.Uint64(), rand.Uint64()))}
}

// usedMerchants помечает занятыми мерчантов каталога, чьё название или вариант написания
// уже встречается в истории пользователя (чтобы новая история не смешивалась со старой).
func usedMerchants(catalog []Merchant, existing []string) map[string]bool {
	have := make(map[string]bool, len(existing))
	for _, n := range existing {
		have[n] = true
	}
	used := map[string]bool{}
	for _, m := range catalog {
		if have[m.Name] {
			used[m.Name] = true
			continue
		}
		for _, v := range m.NameVariants {
			if have[v] {
				used[m.Name] = true
				break
			}
		}
	}
	return used
}

// HistoryParams — параметры генерации истории пользователя.
type HistoryParams struct {
	UserID        uuid.UUID
	Seed          int64
	From, To      time.Time // включительно; период [MinHistoryDays, MaxHistoryDays]
	Cards         []carddomain.Card
	Scenarios     []string // алиасы или точные имена; пусто — случайный набор
	UsedMerchants []string
}

// GenerateHistory создаёт историю операций пользователя. Содержимое детерминировано по
// (Seed, From, To, Scenarios, UsedMerchants); идентификаторы операций случайны.
func GenerateHistory(p HistoryParams) (*History, error) {
	if len(p.Cards) == 0 {
		return nil, validation.New("card_ids", "нужна хотя бы одна карта")
	}
	cfg := apiConfig(p.Seed, p.From, p.To)
	days := daysBetween(cfg.StartDate, cfg.EndDate)
	if days < MinHistoryDays {
		return nil, validation.New("period", fmt.Sprintf("период должен быть не короче %d дней", MinHistoryDays))
	}
	if days > MaxHistoryDays {
		return nil, validation.New("period", "период не может превышать 36 месяцев")
	}
	if len(p.Scenarios) > MaxScenariosPerRequest {
		return nil, validation.New("scenarios", fmt.Sprintf("не более %d сценариев за запрос", MaxScenariosPerRequest))
	}

	g := newGenerator(cfg)
	rng := rand.New(rand.NewPCG(uint64(p.Seed), historySalt))
	cardRNG := newCardRNG(p.Seed, 1)
	ids := randomIDs()

	var kinds []ScenarioKind
	if len(p.Scenarios) == 0 {
		for i, n := 0, intIn(rng, 8, 14); i < n; i++ {
			kinds = append(kinds, g.defs[rng.IntN(len(g.defs))].Kind)
		}
	} else {
		for _, name := range p.Scenarios {
			k, err := resolveScenario(name, rng, g.byKind)
			if err != nil {
				return nil, err
			}
			kinds = append(kinds, k)
		}
	}

	used := usedMerchants(g.catalog, p.UsedMerchants)
	h := &History{}
	for _, kind := range kinds {
		m, ok := g.pickMerchant(kind, used, rng)
		if !ok {
			h.Skipped = append(h.Skipped, fmt.Sprintf("%s: нет свободных получателей", kind))
			continue
		}
		used[m.Name] = true
		run, err := g.runScenario(kind, p.UserID, m, rng, ids, func() uuid.UUID {
			return p.Cards[cardRNG.IntN(len(p.Cards))].ID
		})
		if err != nil {
			h.Skipped = append(h.Skipped, fmt.Sprintf("%s (%s): не помещается в период", kind, m.Name))
			continue
		}
		h.Transactions = append(h.Transactions, run.txs...)
		h.Scenarios = append(h.Scenarios, toResult(run.entry))
	}
	sort.SliceStable(h.Transactions, func(i, j int) bool {
		return h.Transactions[i].TransactionDate.Before(h.Transactions[j].TransactionDate)
	})
	return h, nil
}

// SubscriptionParams — генерация истории одной подписки с заданными периодичностью и диапазоном дат.
type SubscriptionParams struct {
	UserID        uuid.UUID
	Seed          int64
	From, To      time.Time
	Card          carddomain.Card
	Scenario      string            // алиас или точное имя сценария (необязательно, если задан Cadence)
	Cadence       subdomain.Cadence // weekly | monthly | yearly (необязательно, если задан Scenario)
	MerchantName  string            // свой получатель; пусто — из каталога
	Amount        *decimal.Decimal  // типичная сумма; nil — из каталога
	UsedMerchants []string
}

var cadenceDefaultKind = map[subdomain.Cadence]ScenarioKind{
	subdomain.CadenceWeekly:  KindWeeklyFixed,
	subdomain.CadenceMonthly: KindMonthlyFixed,
	subdomain.CadenceYearly:  KindYearly,
}

// GenerateSubscription создаёт операции одной подписки (или другого сценария) в периоде [From, To].
func GenerateSubscription(p SubscriptionParams) (*History, error) {
	cfg := apiConfig(p.Seed, p.From, p.To)
	if !cfg.EndDate.After(cfg.StartDate) {
		return nil, validation.New("period", "дата окончания должна быть позже даты начала")
	}
	if daysBetween(cfg.StartDate, cfg.EndDate) > MaxHistoryDays {
		return nil, validation.New("period", "период не может превышать 36 месяцев")
	}
	if p.Amount != nil && (p.Amount.Sign() <= 0 || p.Amount.GreaterThan(decimal.NewFromInt(1_000_000)) || p.Amount.Exponent() < -2) {
		return nil, validation.New("amount", "сумма от 0.01 до 1000000, не более двух знаков после запятой")
	}

	g := newGenerator(cfg)
	rng := rand.New(rand.NewPCG(uint64(p.Seed), historySalt+1))

	var kind ScenarioKind
	switch {
	case p.Scenario != "":
		k, err := resolveScenario(p.Scenario, rng, g.byKind)
		if err != nil {
			return nil, validation.New("scenario", err.(*validation.Error).Fields["scenarios"])
		}
		kind = k
	case p.Cadence != "":
		k, ok := cadenceDefaultKind[p.Cadence]
		if !ok {
			return nil, validation.New("cadence", "допустимые значения: weekly, monthly, yearly")
		}
		kind = k
	default:
		return nil, validation.New("scenario", "укажите scenario или cadence")
	}
	if p.Cadence != "" && g.byKind[kind].Cadence != p.Cadence {
		return nil, validation.New("cadence", fmt.Sprintf("сценарий %s не соответствует периодичности %s", kind, p.Cadence))
	}

	var m Merchant
	if name := strings.TrimSpace(p.MerchantName); name != "" {
		m = Merchant{Name: name, Category: "Подписки", TypicalAmount: dec(399),
			NameVariants: []string{strings.ToUpper(name), name + " (подписка)"}, Supports: []ScenarioKind{kind}}
	} else {
		picked, ok := g.pickMerchant(kind, usedMerchants(g.catalog, p.UsedMerchants), rng)
		if !ok {
			return nil, validation.New("merchant_name", "свободные получатели закончились — укажите merchant_name")
		}
		m = picked
	}
	if p.Amount != nil {
		m.TypicalAmount = *p.Amount
	}

	run, err := g.runScenario(kind, p.UserID, m, rng, randomIDs(), func() uuid.UUID { return p.Card.ID })
	if err != nil {
		return nil, validation.New("period", "сценарий не помещается в этот период — увеличьте диапазон дат")
	}
	sort.SliceStable(run.txs, func(i, j int) bool { return run.txs[i].TransactionDate.Before(run.txs[j].TransactionDate) })
	return &History{Transactions: run.txs, Scenarios: []ScenarioResult{toResult(run.entry)}}, nil
}
