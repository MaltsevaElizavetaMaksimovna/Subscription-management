package datagenerator

import (
	"github.com/shopspring/decimal"
	"time"

	subdomain "subscriptions_analyze/internal/subscriptions/domain"
)

// trialParams описывает вариант trial-сценария.
type trialParams struct {
	Duration    int    // длительность trial в днях
	Refunded    bool   // возвращено ли тестовое списание
	Outcome     string // converted | cancelled | active
	PriceChange bool   // после trial цена подписки растёт
}

func trialScenario(p trialParams) func(*scenarioCtx) error {
	return func(c *scenarioCtx) error { return c.runTrial(p) }
}

// runTrial генерирует: тестовое списание (DEBIT) → (опц.) возврат (CREDIT) →
// затем, в зависимости от исхода, регулярные месячные списания либо ничего.
// Признаков «это trial» в transactions нет — только в ground truth.
func (c *scenarioCtx) runTrial(p trialParams) error {
	charge := c.cfg.TrialChargeAmounts[c.rng.IntN(len(c.cfg.TrialChargeAmounts))]
	regular := c.m.TypicalAmount
	d := p.Duration

	var t0 time.Time
	switch p.Outcome {
	case OutcomeConverted:
		minPayments := 3
		if p.PriceChange {
			minPayments = 6
		}
		room := c.span() - d - (minPayments-1)*31
		if room < 0 {
			return errDoesNotFit
		}
		t0 = c.offsetDate(min(120, room))
	case OutcomeCancelled:
		room := c.span() - d - 7 // после окончания trial должна пройти неделя без списаний
		if room < 0 {
			return errDoesNotFit
		}
		t0 = c.offsetDate(room)
	case OutcomeActive:
		if c.span() < d {
			return errDoesNotFit
		}
		t0 = c.cfg.EndDate.AddDate(0, 0, -c.intn(1, d-1)) // trial начался за 1..d-1 дней до конца
	}

	refundDelay := 0
	if p.Refunded && p.Outcome != OutcomeActive {
		refundDelay = c.intn(0, 1)
	}
	paidStart := t0.AddDate(0, 0, d)

	chargeID, _ := c.debit(c.m.Name, charge, t0)
	trial := &TrialTruth{
		Detected:              true,
		Outcome:               p.Outcome,
		DurationDays:          d,
		ChargeAmount:          money(charge),
		Refunded:              p.Refunded,
		StartDate:             fmtDate(t0),
		ExpectedPaidStartDate: fmtDate(paidStart),
		Active:                p.Outcome == OutcomeActive,
		ChargeTransactionID:   &chargeID,
	}
	if p.Refunded {
		refundID, _ := c.credit(c.m.Name, charge, t0.AddDate(0, 0, refundDelay))
		trial.RefundTransactionID = &refundID
		c.event(TruthEvent{Type: EventRefund, Date: fmtDate(t0.AddDate(0, 0, refundDelay)),
			TransactionID: &refundID, RelatedTransactionID: &chargeID})
	}
	c.entry.Trial = trial

	switch p.Outcome {
	case OutcomeActive:
		days := daysBetween(c.cfg.EndDate, paidStart)
		trial.DaysToPaidStart = &days
	case OutcomeConverted:
		dates := monthlyDates(paidStart, c.cfg.EndDate)
		k := -1
		var newAmt = regular
		if p.PriceChange {
			k = c.intn(2, len(dates)-2)
			newAmt = c.priceIncrease(regular)
		}
		for i, dt := range dates {
			a := regular
			if k >= 0 && i >= k {
				a = newAmt
			}
			id, ok := c.regular(c.m.Name, a, dt)
			if ok && i == k {
				c.event(TruthEvent{Type: EventPriceChange, Date: fmtDate(dt), TransactionID: &id,
					FromAmount: money(regular), ToAmount: money(newAmt)})
			}
		}
		c.setSubscription(subdomain.CadenceMonthly, regular)
	}
	return nil
}

// ---- небольшие списания, которые НЕ являются trial --------------------------

func (c *scenarioCtx) notTrial() {
	c.entry.Trial = &TrialTruth{Detected: false, Outcome: OutcomeNotTrial}
}

func (c *scenarioCtx) smallCharge() decimal.Decimal {
	return c.cfg.TrialChargeAmounts[c.rng.IntN(len(c.cfg.TrialChargeAmounts))]
}

// SMALL_CHARGE_ONLY — одно маленькое списание и больше ничего.
func runSmallChargeOnly(c *scenarioCtx) error {
	c.notTrial()
	c.debit(c.m.Name, c.smallCharge(), c.offsetDate(c.span()))
	return nil
}

// SMALL_CHARGE_REFUND_ONLY — маленькое списание и возврат; больше ничего.
func runSmallChargeRefundOnly(c *scenarioCtx) error {
	c.notTrial()
	a := c.smallCharge()
	d := c.offsetDate(c.span() - 1)
	chargeID, _ := c.debit(c.m.Name, a, d)
	refundDay := d.AddDate(0, 0, c.intn(0, 1))
	refundID, _ := c.credit(c.m.Name, a, refundDay)
	c.event(TruthEvent{Type: EventRefund, Date: fmtDate(refundDay), TransactionID: &refundID, RelatedTransactionID: &chargeID})
	return nil
}

// SMALL_CHARGE_REPEATED_RANDOM — 1 ₽, ещё 1 ₽ через неделю, затем случайные покупки.
func runSmallChargeRepeatedRandom(c *scenarioCtx) error {
	room := c.span() - 40
	if room < 0 {
		return errDoesNotFit
	}
	c.notTrial()
	a := c.smallCharge()
	t0 := c.offsetDate(room)
	c.debit(c.m.Name, a, t0)
	c.debit(c.m.Name, a, t0.AddDate(0, 0, 7))
	for i, n := 0, c.intn(2, 4); i < n; i++ {
		c.debit(c.m.Name, lognormal(c.rng, c.m.TypicalAmount, 0.6, 10), t0.AddDate(0, 0, c.intn(10, 35)))
	}
	return nil
}
