package datagenerator

import (
	"github.com/shopspring/decimal"

	subdomain "subscriptions_analyze/internal/subscriptions/domain"
	txdomain "subscriptions_analyze/internal/transactions/domain"
)

// ---- положительные сценарии ------------------------------------------------

// MONTHLY_FIXED — идеальная месячная подписка, без шума.
func runMonthlyFixed(c *scenarioCtx) error {
	first, err := c.monthlyStart(6)
	if err != nil {
		return err
	}
	amt := c.m.TypicalAmount
	for _, d := range monthlyDates(first, c.cfg.EndDate) {
		c.regular(c.m.Name, amt, d)
	}
	c.setSubscription(subdomain.CadenceMonthly, amt)
	return nil
}

// MONTHLY_DATE_JITTER — месячная подписка со смещением даты ±1..3 дня.
func runMonthlyDateJitter(c *scenarioCtx) error {
	first, err := c.monthlyStart(6)
	if err != nil {
		return err
	}
	j := clamp(c.cfg.Noise.DateJitterDays, 1, 3)
	amt := c.m.TypicalAmount
	dates := monthlyDates(first, c.cfg.EndDate)
	for i, base := range dates {
		if c.maybeMissed(i, len(dates), base) {
			continue
		}
		c.regular(c.m.Name, amt, base.AddDate(0, 0, c.intn(-j, j)))
	}
	c.setSubscription(subdomain.CadenceMonthly, amt)
	return nil
}

// MONTHLY_AMOUNT_VARIATION — небольшие колебания суммы (399, 409, 399, 419 ...).
func runMonthlyAmountVariation(c *scenarioCtx) error {
	first, err := c.monthlyStart(6)
	if err != nil {
		return err
	}
	base := c.m.TypicalAmount
	step := amountStep(base)
	dates := monthlyDates(first, c.cfg.EndDate)
	for i, d := range dates {
		if c.maybeMissed(i, len(dates), d) {
			continue
		}
		a := base
		if c.cfg.Noise.AmountVariation > 0 {
			a = uniformAround(c.rng, base, c.cfg.Noise.AmountVariation, step)
		}
		c.regular(c.m.Name, a, d)
	}
	c.setSubscription(subdomain.CadenceMonthly, base)
	return nil
}

// WEEKLY_FIXED — недельная подписка до конца dataset.
func runWeeklyFixed(c *scenarioCtx) error {
	room := c.span() - 11*7
	if room < 0 {
		return errDoesNotFit
	}
	first := c.offsetDate(min(60, room))
	j := min(c.cfg.Noise.DateJitterDays, 1)
	amt := c.m.TypicalAmount
	dates := weeklyDates(first, c.cfg.EndDate)
	for i, base := range dates {
		if c.maybeMissed(i, len(dates), base) {
			continue
		}
		c.regular(c.m.Name, amt, base.AddDate(0, 0, c.intn(-j, j)))
	}
	c.setSubscription(subdomain.CadenceWeekly, amt)
	return nil
}

// YEARLY — годовая подписка (2–3 платежа); с вероятностью 0.5 последний платёж чуть дороже.
func runYearly(c *scenarioCtx) error {
	if c.span() < 365 {
		return errDoesNotFit
	}
	first := c.offsetDate(c.span() - 365)
	dates := yearlyDates(first, c.cfg.EndDate)
	if len(dates) < 2 {
		return errDoesNotFit
	}
	base := c.m.TypicalAmount
	bump := c.chance(0.5)
	factor := 1.05 + 0.05*c.rng.Float64()
	for i, d := range dates {
		a := base
		isBump := bump && i == len(dates)-1
		if isBump {
			a = roundTo(base.Mul(decimal.NewFromFloat(factor)), 10)
		}
		id, ok := c.regular(c.m.Name, a, d)
		if ok && isBump {
			c.event(TruthEvent{Type: EventPriceChange, Date: fmtDate(d), TransactionID: &id,
				FromAmount: money(base), ToAmount: money(a)})
		}
	}
	c.setSubscription(subdomain.CadenceYearly, base)
	return nil
}

// priceIncrease возвращает новую цену, выше базовой минимум на 10%.
func (c *scenarioCtx) priceIncrease(base decimal.Decimal) decimal.Decimal {
	pct := 0.15 + 0.15*c.rng.Float64()
	return roundTo(base.Mul(decimal.NewFromFloat(1+pct)), 10)
}

// MONTHLY_PRICE_CHANGE — рост цены на 15–30%, новая цена держится минимум 2 платежа.
func runMonthlyPriceChange(c *scenarioCtx) error {
	first, err := c.monthlyStart(6)
	if err != nil {
		return err
	}
	base := c.m.TypicalAmount
	dates := monthlyDates(first, c.cfg.EndDate)
	k := c.intn(3, len(dates)-2)
	newAmt := c.priceIncrease(base)
	for i, d := range dates {
		a := base
		if i >= k {
			a = newAmt
		}
		id, ok := c.regular(c.m.Name, a, d)
		if ok && i == k {
			c.event(TruthEvent{Type: EventPriceChange, Date: fmtDate(d), TransactionID: &id,
				FromAmount: money(base), ToAmount: money(newAmt)})
		}
	}
	c.setSubscription(subdomain.CadenceMonthly, base)
	return nil
}

// MONTHLY_MISSED_PAYMENT — ровно один пропущенный платёж в середине ряда.
func runMonthlyMissedPayment(c *scenarioCtx) error {
	first, err := c.monthlyStart(7)
	if err != nil {
		return err
	}
	amt := c.m.TypicalAmount
	dates := monthlyDates(first, c.cfg.EndDate)
	skip := c.intn(2, len(dates)-3)
	for i, d := range dates {
		if i == skip {
			c.event(TruthEvent{Type: EventMissedPayment, Date: fmtDate(d)})
			continue
		}
		c.regular(c.m.Name, amt, d)
	}
	c.setSubscription(subdomain.CadenceMonthly, amt)
	return nil
}

// MONTHLY_FAILED_CHARGE — одно списание отклонено (FAILED), повтор успешен через 2 дня.
func runMonthlyFailedCharge(c *scenarioCtx) error {
	first, err := c.monthlyStart(7)
	if err != nil {
		return err
	}
	amt := c.m.TypicalAmount
	dates := monthlyDates(first, c.cfg.EndDate)
	f := c.intn(2, len(dates)-3)
	for i, d := range dates {
		if i != f {
			c.regular(c.m.Name, amt, d)
			continue
		}
		failedID, _ := c.add(c.m.Name, amt, d, txdomain.TransactionTypeDebit, txdomain.TransactionStatusFailed)
		retryID, _ := c.regular(c.m.Name, amt, d.AddDate(0, 0, 2))
		c.event(TruthEvent{Type: EventFailedCharge, Date: fmtDate(d),
			TransactionID: &failedID, RelatedTransactionID: &retryID})
	}
	c.setSubscription(subdomain.CadenceMonthly, amt)
	return nil
}

// MERCHANT_NAME_VARIATIONS — месячная подписка, у которой меняется написание получателя.
func runMerchantNameVariations(c *scenarioCtx) error {
	first, err := c.monthlyStart(6)
	if err != nil {
		return err
	}
	if len(c.m.NameVariants) == 0 {
		return errDoesNotFit
	}
	amt := c.m.TypicalAmount
	pick := func() string { return c.m.NameVariants[c.rng.IntN(len(c.m.NameVariants))] }
	for i, d := range monthlyDates(first, c.cfg.EndDate) {
		name := c.m.Name
		if i == 1 || c.chance(c.cfg.Noise.MerchantNameVariation) { // i==1 гарантирует ≥2 написаний
			name = pick()
		}
		c.regular(name, amt, d)
	}
	c.setSubscription(subdomain.CadenceMonthly, amt)
	return nil
}

// ---- отрицательные сценарии ------------------------------------------------

// NEG_WEEKLY_VARIABLE_AMOUNT — почти каждую неделю, но суммы сильно меняются.
func runNegWeeklyVariable(c *scenarioCtx) error {
	room := c.span() - 11*7
	if room < 0 {
		return errDoesNotFit
	}
	first := c.offsetDate(min(30, room))
	j := min(c.cfg.Noise.DateJitterDays, 1)
	for _, d := range weeklyDates(first, c.cfg.EndDate) {
		if c.chance(0.1) { // иногда визит пропускается
			continue
		}
		c.debit(c.m.Name, lognormal(c.rng, c.m.TypicalAmount, 0.5, 10), d.AddDate(0, 0, c.intn(-j, j)))
	}
	return nil
}

// NEG_MONTHLY_VARIABLE_AMOUNT — точные ежемесячные даты, но суммы сильно различаются.
func runNegMonthlyVariable(c *scenarioCtx) error {
	first, err := c.monthlyStart(6)
	if err != nil {
		return err
	}
	for _, d := range monthlyDates(first, c.cfg.EndDate) {
		c.debit(c.m.Name, lognormal(c.rng, c.m.TypicalAmount, 0.8, 10), d)
	}
	return nil
}

// NEG_IRREGULAR_REPEATING — мерчант повторяется, но устойчивой периодичности нет.
func runNegIrregular(c *scenarioCtx) error {
	t := c.offsetDate(20)
	for n := 0; n < 10; n++ {
		t = t.AddDate(0, 0, c.intn(8, 45))
		if t.After(c.cfg.EndDate) {
			break
		}
		c.debit(c.m.Name, lognormal(c.rng, c.m.TypicalAmount, 0.7, 10), t)
	}
	return nil
}

// NEG_RANDOM_PURCHASES — несколько разрозненных покупок (иногда две подряд).
func runNegRandomPurchases(c *scenarioCtx) error {
	n := c.intn(3, 6)
	for i := 0; i < n; i++ {
		d := c.cfg.StartDate.AddDate(0, 0, c.rng.IntN(c.span()+1))
		c.debit(c.m.Name, lognormal(c.rng, c.m.TypicalAmount, 0.9, 10), d)
		if i == 0 && c.chance(0.5) {
			c.debit(c.m.Name, lognormal(c.rng, c.m.TypicalAmount, 0.9, 10), d.AddDate(0, 0, c.intn(1, 3)))
		}
	}
	return nil
}

// NEG_RENT — аренда: фиксированная сумма раз в месяц, но это не подписка (сложный negative).
func runNegRent(c *scenarioCtx) error {
	first, err := c.monthlyStart(6)
	if err != nil {
		return err
	}
	for _, d := range monthlyDates(first, c.cfg.EndDate) {
		c.debit(c.m.Name, c.m.TypicalAmount, d)
	}
	return nil
}

// NEG_UTILITIES — коммуналка: раз в месяц, сумма колеблется (CV ≈ 0.10–0.20), не подписка.
func runNegUtilities(c *scenarioCtx) error {
	first, err := c.monthlyStart(6)
	if err != nil {
		return err
	}
	for _, d := range monthlyDates(first, c.cfg.EndDate) {
		d = d.AddDate(0, 0, c.intn(-2, 2))
		c.debit(c.m.Name, uniformAround(c.rng, c.m.TypicalAmount, 0.28, 10), d)
	}
	return nil
}
