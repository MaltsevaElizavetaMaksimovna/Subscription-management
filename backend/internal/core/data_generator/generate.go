package datagenerator

import (
	"errors"
	"fmt"
	"math/rand/v2"
	"sort"

	"github.com/google/uuid"

	carddomain "subscriptions_analyze/internal/cards/domain"
	txdomain "subscriptions_analyze/internal/transactions/domain"
	userdomain "subscriptions_analyze/internal/users/domain"
)

// windowSize — сколько «обязательных» сценариев получает каждый пользователь.
// Окна соседних пользователей идут встык по кругу, поэтому уже ≥ ceil(N/windowSize)
// пользователей покрывают все сценарии.
const windowSize = 10

// Dataset — результат генерации.
type Dataset struct {
	Config       Config
	Users        []userdomain.User
	Cards        []carddomain.Card
	Transactions []txdomain.Transaction // MerchantID пуст; имя — в MerchantName
	GroundTruth  GroundTruth
}

// Generate создаёт dataset со встроенным каталогом. Детерминирован: Config → Dataset.
func Generate(cfg Config) (*Dataset, error) { return GenerateWithCatalog(cfg, DefaultCatalog()) }

// GenerateWithCatalog — то же с пользовательским каталогом мерчантов.
func GenerateWithCatalog(cfg Config, catalog []Merchant) (*Dataset, error) {
	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("invalid generator config: %w", err)
	}
	defs := scenarioDefs()
	byKind := make(map[ScenarioKind]scenarioDef, len(defs))
	for _, d := range defs {
		byKind[d.Kind] = d
		found := false
		for _, m := range catalog {
			if m.supports(d.Kind) {
				found = true
				break
			}
		}
		if !found {
			return nil, fmt.Errorf("catalog has no merchant for scenario %s", d.Kind)
		}
	}
	g := &generator{cfg: cfg, catalog: catalog, defs: defs, byKind: byKind}

	ds := &Dataset{Config: cfg}
	ds.GroundTruth = GroundTruth{
		SchemaVersion: GroundTruthSchemaVersion,
		Meta: TruthMeta{
			Seed: cfg.Seed, StartDate: fmtDate(cfg.StartDate), EndDate: fmtDate(cfg.EndDate),
			Currency: cfg.Currency,
		},
	}
	for i := 0; i < cfg.Users; i++ {
		u := g.generateUser(i)
		ds.Users = append(ds.Users, u.user)
		ds.Cards = append(ds.Cards, u.cards...)
		ds.Transactions = append(ds.Transactions, u.txs...)
		ds.GroundTruth.Entries = append(ds.GroundTruth.Entries, u.entries...)
		ds.GroundTruth.Meta.SkippedScenarios = append(ds.GroundTruth.Meta.SkippedScenarios, u.skipped...)
		ds.GroundTruth.Meta.UserIDs = append(ds.GroundTruth.Meta.UserIDs, u.user.ID)
	}
	ds.GroundTruth.Meta.TransactionCount = len(ds.Transactions)
	return ds, nil
}

type generator struct {
	cfg     Config
	catalog []Merchant
	defs    []scenarioDef
	byKind  map[ScenarioKind]scenarioDef
}

type userOut struct {
	user    userdomain.User
	cards   []carddomain.Card
	txs     []txdomain.Transaction
	entries []TruthEntry
	skipped []string
}

// generateUser полностью определяется (seed, idx): у каждого пользователя свой RNG,
// поэтому добавление пользователей не меняет данные предыдущих.
func (g *generator) generateUser(idx int) userOut {
	rng := rand.New(rand.NewPCG(uint64(g.cfg.Seed), uint64(idx)+1))
	ids := randReader{rng}

	name := fmt.Sprintf("User %d", idx+1)
	out := userOut{user: userdomain.User{ID: newID(ids), AuthType: userdomain.AuthTypeGuest, DisplayName: &name}}

	// Карты генерируются на отдельном RNG, чтобы не менять операции пользователя.
	cardRNG := newCardRNG(g.cfg.Seed, idx)
	out.cards = GenerateCards(cardRNG, out.user.ID, intIn(cardRNG, cardsPerUserMin, cardsPerUserMax))

	used := map[string]bool{}
	for _, kind := range g.plan(idx, rng) {
		m, ok := g.pickMerchant(kind, used, rng)
		if !ok {
			out.skipped = append(out.skipped, fmt.Sprintf("user %d %s: no free merchant", idx+1, kind))
			continue
		}
		used[m.Name] = true

		run, err := g.runScenario(kind, out.user.ID, m, rng, ids, func() uuid.UUID {
			// Все операции сценария проводятся с одной картой пользователя.
			return out.cards[cardRNG.IntN(len(out.cards))].ID
		})
		if err != nil {
			out.skipped = append(out.skipped, fmt.Sprintf("user %d %s (%s): %v", idx+1, kind, m.Name, err))
			continue
		}
		out.txs = append(out.txs, run.txs...)
		out.entries = append(out.entries, run.entry)
	}
	sort.SliceStable(out.txs, func(i, j int) bool {
		return out.txs[i].TransactionDate.Before(out.txs[j].TransactionDate)
	})
	return out
}

// plan: «окно» обязательных сценариев + случайные дополнительные до целевого числа мерчантов.
func (g *generator) plan(idx int, rng *rand.Rand) []ScenarioKind {
	n := len(g.defs)
	target := intIn(rng, g.cfg.MerchantsMin, g.cfg.MerchantsMax)
	w := min(windowSize, target)
	start := (idx * windowSize) % n

	kinds := make([]ScenarioKind, 0, target)
	for j := 0; j < w; j++ {
		kinds = append(kinds, g.defs[(start+j)%n].Kind)
	}
	for len(kinds) < target {
		kinds = append(kinds, g.defs[rng.IntN(n)].Kind)
	}
	return kinds
}

func (g *generator) pickMerchant(kind ScenarioKind, used map[string]bool, rng *rand.Rand) (Merchant, bool) {
	var cands []Merchant
	for _, m := range g.catalog {
		if !used[m.Name] && m.supports(kind) {
			cands = append(cands, m)
		}
	}
	if len(cands) == 0 {
		return Merchant{}, false
	}
	return cands[rng.IntN(len(cands))], true
}

// UserIDs возвращает идентификаторы сгенерированных пользователей.
func (d *Dataset) UserIDs() []uuid.UUID { return d.GroundTruth.Meta.UserIDs }

// scenarioRun — результат одного сценария одного пользователя.
type scenarioRun struct {
	txs   []txdomain.Transaction
	entry TruthEntry
}

// runScenario выполняет сценарий для мерчанта. Возвращает errDoesNotFit, если сценарий
// не помещается в диапазон дат; pickCard вызывается только после успешного выполнения.
func (g *generator) runScenario(kind ScenarioKind, userID uuid.UUID, m Merchant, rng *rand.Rand,
	ids randReader, pickCard func() uuid.UUID) (*scenarioRun, error) {

	def := g.byKind[kind]
	cat := m.Category
	c := &scenarioCtx{
		cfg: &g.cfg, rng: rng, ids: ids, userID: userID, m: m, cat: &cat,
		entry: &TruthEntry{
			UserID: userID, Scenario: kind, Description: def.Description,
			Merchant: m.Name, Category: m.Category,
			Subscription: SubscriptionTruth{Expected: false},
		},
	}
	if err := def.run(c); err != nil {
		if errors.Is(err, errDoesNotFit) {
			return nil, err
		}
		panic(err) // сценарии возвращают только errDoesNotFit
	}
	c.finalize()

	card := pickCard()
	c.entry.CardID = card
	for i := range c.txs {
		c.txs[i].CardID = card
	}
	return &scenarioRun{txs: c.txs, entry: *c.entry}, nil
}
