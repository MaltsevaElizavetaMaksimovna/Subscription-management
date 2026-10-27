package datagenerator

import (
	"errors"
	"math/rand/v2"

	"github.com/google/uuid"

	txdomain "subscriptions_analyze/internal/transactions/domain"
)

// generator - набор определений сценариев и каталог мерчантов.
type generator struct {
	cfg     Config
	catalog []Merchant
	defs    []scenarioDef
	byKind  map[ScenarioKind]scenarioDef
}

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
