package datagenerator

import (
	"errors"
	"math/rand/v2"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	subdomain "subscriptions_analyze/internal/subscriptions/domain"
	txdomain "subscriptions_analyze/internal/transactions/domain"
)

// ScenarioKind — идентификатор сценария.
type ScenarioKind string

const (
	// Положительные (подписки)
	KindMonthlyFixed           ScenarioKind = "MONTHLY_FIXED"
	KindMonthlyDateJitter      ScenarioKind = "MONTHLY_DATE_JITTER"
	KindMonthlyAmountVariation ScenarioKind = "MONTHLY_AMOUNT_VARIATION"
	KindWeeklyFixed            ScenarioKind = "WEEKLY_FIXED"
	KindYearly                 ScenarioKind = "YEARLY"
	KindMonthlyPriceChange     ScenarioKind = "MONTHLY_PRICE_CHANGE"
	KindMonthlyMissedPayment   ScenarioKind = "MONTHLY_MISSED_PAYMENT"
	KindMonthlyFailedCharge    ScenarioKind = "MONTHLY_FAILED_CHARGE"
	KindMerchantNameVariations ScenarioKind = "MERCHANT_NAME_VARIATIONS"

	// Отрицательные (НЕ подписки)
	KindNegWeeklyVariable  ScenarioKind = "NEG_WEEKLY_VARIABLE_AMOUNT"
	KindNegMonthlyVariable ScenarioKind = "NEG_MONTHLY_VARIABLE_AMOUNT"
	KindNegIrregular       ScenarioKind = "NEG_IRREGULAR_REPEATING"
	KindNegRandomPurchases ScenarioKind = "NEG_RANDOM_PURCHASES"
	KindNegRent            ScenarioKind = "NEG_RENT"
	KindNegUtilities       ScenarioKind = "NEG_UTILITIES"

	// Trial
	KindTrial3DThenMonthly         ScenarioKind = "TRIAL_3D_THEN_MONTHLY"
	KindTrial7DThenMonthly         ScenarioKind = "TRIAL_7D_THEN_MONTHLY"
	KindTrial14DThenMonthly        ScenarioKind = "TRIAL_14D_THEN_MONTHLY"
	KindTrial7DNoRefundThenMonthly ScenarioKind = "TRIAL_7D_NO_REFUND_THEN_MONTHLY"
	KindTrialCancelled             ScenarioKind = "TRIAL_CANCELLED"
	KindTrialActive14D             ScenarioKind = "TRIAL_ACTIVE_14D"
	KindTrialActive7D              ScenarioKind = "TRIAL_ACTIVE_7D"
	KindTrialThenPriceChange       ScenarioKind = "TRIAL_THEN_PRICE_CHANGE"

	// Небольшие списания, которые НЕ являются trial
	KindSmallChargeOnly           ScenarioKind = "SMALL_CHARGE_ONLY"
	KindSmallChargeRefundOnly     ScenarioKind = "SMALL_CHARGE_REFUND_ONLY"
	KindSmallChargeRepeatedRandom ScenarioKind = "SMALL_CHARGE_REPEATED_RANDOM"
)

// Названия видов шума (для документации и ScenarioInfo).
const (
	NoiseDateJitter      = "date_jitter"
	NoiseAmountVariation = "amount_variation"
	NoiseMissedPayment   = "missed_payment"
	NoiseMerchantName    = "merchant_name_variation"
	NoisePriceChange     = "price_change"
	NoiseFailedCharge    = "failed_charge"
	NoiseRefund          = "refund"
	NoiseNone            = "-"
)

// errDoesNotFit — сценарий не помещается в заданный диапазон дат.
var errDoesNotFit = errors.New("scenario does not fit the date range")

type scenarioDef struct {
	Kind         ScenarioKind
	Description  string
	Subscription bool              // ground truth: подписка ожидается
	Cadence      subdomain.Cadence // пусто для не-подписок
	Noise        []string
	run          func(*scenarioCtx) error
}

// ScenarioInfo — публичное описание сценария (для документации/CLI).
type ScenarioInfo struct {
	Kind         ScenarioKind
	Description  string
	Subscription bool
	Cadence      string
	Noise        []string
}

// Scenarios возвращает список всех сценариев по порядку.
func Scenarios() []ScenarioInfo {
	var out []ScenarioInfo
	for _, d := range scenarioDefs() {
		out = append(out, ScenarioInfo{d.Kind, d.Description, d.Subscription, string(d.Cadence), d.Noise})
	}
	return out
}

// scenarioCtx — контекст выполнения одного сценария одного пользователя у одного мерчанта.
type scenarioCtx struct {
	cfg    *Config
	rng    *rand.Rand
	ids    randReader
	userID uuid.UUID
	m      Merchant
	cat    *string
	entry  *TruthEntry
	txs    []txdomain.Transaction

	regularDates []time.Time // даты платежей, составляющих подписку
}

func (c *scenarioCtx) intn(lo, hi int) int   { return intIn(c.rng, lo, hi) }
func (c *scenarioCtx) chance(p float64) bool { return c.rng.Float64() < p }
func (c *scenarioCtx) span() int             { return daysBetween(c.cfg.StartDate, c.cfg.EndDate) }

func (c *scenarioCtx) inRange(d time.Time) bool {
	return !d.Before(c.cfg.StartDate) && !d.After(c.cfg.EndDate)
}

func (c *scenarioCtx) offsetDate(maxOffset int) time.Time {
	return c.cfg.StartDate.AddDate(0, 0, c.intn(0, maxOffset))
}

// add создаёт транзакцию. Операции вне диапазона дат молча отбрасываются (ok=false).
func (c *scenarioCtx) add(name string, amt decimal.Decimal, day time.Time,
	typ txdomain.TransactionType, st txdomain.TransactionStatus) (uuid.UUID, bool) {
	if !c.inRange(day) {
		return uuid.Nil, false
	}
	id := newID(c.ids)
	c.txs = append(c.txs, txdomain.Transaction{
		ID: id, UserID: c.userID, MerchantName: name, Amount: amt, Currency: c.cfg.Currency,
		TransactionDate: day, Type: typ, Status: st, Category: c.cat, IsSynthetic: true,
	})
	c.entry.TransactionIDs = append(c.entry.TransactionIDs, id)
	for _, n := range c.entry.MerchantNames {
		if n == name {
			return id, true
		}
	}
	c.entry.MerchantNames = append(c.entry.MerchantNames, name)
	return id, true
}

func (c *scenarioCtx) debit(name string, amt decimal.Decimal, day time.Time) (uuid.UUID, bool) {
	return c.add(name, amt, day, txdomain.TransactionTypeDebit, txdomain.TransactionStatusCompleted)
}

func (c *scenarioCtx) credit(name string, amt decimal.Decimal, day time.Time) (uuid.UUID, bool) {
	return c.add(name, amt, day, txdomain.TransactionTypeCredit, txdomain.TransactionStatusCompleted)
}

// regular — платёж, входящий в подписку (учитывается в ground truth).
func (c *scenarioCtx) regular(name string, amt decimal.Decimal, day time.Time) (uuid.UUID, bool) {
	id, ok := c.debit(name, amt, day)
	if ok {
		c.regularDates = append(c.regularDates, day)
	}
	return id, ok
}

func (c *scenarioCtx) setSubscription(cad subdomain.Cadence, amt decimal.Decimal) {
	c.entry.Subscription = SubscriptionTruth{Expected: true, Cadence: string(cad), Amount: money(amt)}
}

func (c *scenarioCtx) event(e TruthEvent) { c.entry.Events = append(c.entry.Events, e) }

// maybeMissed решает, пропустить ли i-й платёж (кроме первого и последнего).
func (c *scenarioCtx) maybeMissed(i, n int, date time.Time) bool {
	if i == 0 || i == n-1 || !c.chance(c.cfg.Noise.MissedPaymentProbability) {
		return false
	}
	c.event(TruthEvent{Type: EventMissedPayment, Date: fmtDate(date)})
	return true
}

// monthlyStart выбирает дату первого платежа так, чтобы поместилось minPayments платежей.
func (c *scenarioCtx) monthlyStart(minPayments int) (time.Time, error) {
	room := c.span() - (minPayments-1)*31
	if room < 0 {
		return time.Time{}, errDoesNotFit
	}
	return c.offsetDate(min(45, room)), nil
}

func (c *scenarioCtx) finalize() {
	if c.entry.Subscription.Expected && len(c.regularDates) > 0 {
		first, last := c.regularDates[0], c.regularDates[0]
		for _, d := range c.regularDates {
			if d.Before(first) {
				first = d
			}
			if d.After(last) {
				last = d
			}
		}
		c.entry.Subscription.FirstChargeDate = fmtDate(first)
		c.entry.Subscription.LastChargeDate = fmtDate(last)
		c.entry.Subscription.Payments = len(c.regularDates)
	}
}
