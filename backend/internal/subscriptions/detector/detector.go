package detector

import (
	"math"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	subdomain "subscriptions_analyze/internal/subscriptions/domain"
	txdomain "subscriptions_analyze/internal/transactions/domain"
)

type detector struct {
	cfg  Config
	asOf time.Time
}

// activeTrialConfidence - уверенность для активного пробного периода: по одному тестовому списанию
// ничего регулярного определить нельзя, остаётся эвристика «свежее списание + возврат».
const activeTrialConfidence = 0.70

// Detect находит подписки в операциях одного пользователя. Результат детерминирован: порядок -
// по названию и периодичности. Операции других статусов и направлений, кроме COMPLETED DEBIT/CREDIT,
// игнорируются.
func Detect(txs []txdomain.Transaction, cfg Config) []Candidate {
	asOf := dateOnly(cfg.AsOf)
	if cfg.AsOf.IsZero() {
		for _, t := range txs {
			if d := dateOnly(t.TransactionDate); d.After(asOf) {
				asOf = d
			}
		}
	}
	d := &detector{cfg: cfg, asOf: asOf}

	frags := d.mergeFragments(buildFragments(txs))
	var out []Candidate
	for _, f := range frags {
		if c := d.analyze(f); c != nil {
			out = append(out, *c)
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].MerchantName != out[j].MerchantName {
			return out[i].MerchantName < out[j].MerchantName
		}
		return out[i].Cadence < out[j].Cadence
	})
	return out
}

// analyze проверяет одну группу операций и строит кандидата либо возвращает nil.
func (d *detector) analyze(f *fragment) *Candidate {
	category := dominantCategory(f.debits)
	if d.excluded(category) {
		return nil
	}
	regular, probes := d.splitProbes(f.debits)
	if len(regular) == 0 {
		return d.activeTrial(f, probes, category)
	}

	fit := bestFit(datesOf(regular))
	if !fit.good {
		return nil
	}
	am := analyzeAmounts(amountsOf(regular), fit.spec.cadence, d.cfg.AmountTolerance)
	if !am.ok {
		return nil
	}
	first, last := dateOnly(regular[0].TransactionDate), dateOnly(regular[len(regular)-1].TransactionDate)
	if d.asOf.After(last.AddDate(0, 0, int(2.5*fit.spec.periodDays))) {
		return nil // ряд оборвался: подписку, скорее всего, отменили
	}

	conf := confidence(fit, am)
	c := &Candidate{
		MerchantName: displayName(f.names), MerchantNames: sortedNames(f.names), Category: category,
		Cadence: fit.spec.cadence, Amount: am.current, PreviousAmount: am.previous, Currency: f.currency,
		CardID: dominantCard(regular), Confidence: conf,
		FirstSeen: first, LastSeen: last, NextExpected: fit.nextExpected,
		PaymentsCount: len(regular), MissedCount: fit.missed(),
	}
	charges := toCharges(regular, false)
	if probe, gap, ok := d.trialBefore(probes, first); ok {
		refunded := d.refunded(f, probe)
		c.Trial = &Trial{
			DurationDays: gap, ProbeAmount: probe.Amount, Refunded: refunded,
			StartDate: dateOnly(probe.TransactionDate), ExpectedPaidStart: first,
		}
		charges = append(toCharges([]txdomain.Transaction{probe}, true), charges...)
		c.FirstSeen = dateOnly(probe.TransactionDate)
		c.Confidence = round3(math.Min(0.99, conf+0.02)) // пробный период перед рядом - дополнительное подтверждение
	}
	c.Charges = charges
	if c.Confidence < d.cfg.MinConfidence {
		return nil
	}
	c.Explanation = explain(c, f)
	return c
}

// ---- пробный период --------------------------------------------------------------

// splitProbes делит списания на регулярные и тестовые. Тестовое - сумма не больше TinyChargeMax
// и не больше TinyChargeShare от медианы обычных списаний. Если обычных списаний нет вовсе,
// все списания считаются тестовыми.
func (d *detector) splitProbes(debits []txdomain.Transaction) (regular, probes []txdomain.Transaction) {
	big := d.nonTiny(debits)
	if len(big) == 0 {
		return nil, debits
	}
	share := decimal.NewFromFloat(d.cfg.TinyChargeShare).Mul(medianDec(amountsOf(big)))
	for _, t := range debits {
		if t.Amount.GreaterThan(decimal.Min(share, d.tinyMax(t.Currency))) {
			regular = append(regular, t)
		} else {
			probes = append(probes, t)
		}
	}
	return regular, probes
}

// trialBefore ищет тестовое списание непосредственно перед первым регулярным платежом: последнее
// из тестовых раньше first, не дальше MaxTrialDays дней. gap - длительность пробного периода.
func (d *detector) trialBefore(probes []txdomain.Transaction, first time.Time) (txdomain.Transaction, int, bool) {
	var best txdomain.Transaction
	found := false
	for _, p := range probes {
		if dateOnly(p.TransactionDate).Before(first) && (!found || p.TransactionDate.After(best.TransactionDate)) {
			best, found = p, true
		}
	}
	if !found {
		return best, 0, false
	}
	gap := daysBetween(dateOnly(best.TransactionDate), first)
	if gap < 1 || gap > d.cfg.MaxTrialDays {
		return best, 0, false
	}
	return best, gap, true
}

// refunded - есть ли возврат тестового списания (зачисление той же суммы в окне RefundWindowDays).
func (d *detector) refunded(f *fragment, probe txdomain.Transaction) bool {
	p := dateOnly(probe.TransactionDate)
	for _, c := range f.credits {
		cd := dateOnly(c.TransactionDate)
		if c.Amount.Equal(probe.Amount) && !cd.Before(p) && !cd.After(p.AddDate(0, 0, d.cfg.RefundWindowDays)) {
			return true
		}
	}
	return false
}

// trialLengths - стандартные длительности пробного периода, дней.
var trialLengths = []int{3, 7, 14, 30}

// activeTrial распознаёт активный пробный период: у получателя нет других списаний, кроме одного
// свежего тестового (не старше ActiveTrialDays дней) с возвратом. Сумма подписки после пробного
// периода неизвестна, в Amount подставляется сумма тестового списания.
func (d *detector) activeTrial(f *fragment, probes []txdomain.Transaction, category string) *Candidate {
	if len(probes) != 1 {
		return nil
	}
	p := probes[0]
	start := dateOnly(p.TransactionDate)
	elapsed := daysBetween(start, d.asOf)
	if elapsed < 0 || elapsed > d.cfg.ActiveTrialDays || !d.refunded(f, p) {
		return nil
	}
	length := trialLengths[len(trialLengths)-1]
	for _, l := range trialLengths {
		if l >= elapsed {
			length = l
			break
		}
	}
	paidStart := start.AddDate(0, 0, length)
	c := &Candidate{
		MerchantName: displayName(f.names), MerchantNames: sortedNames(f.names), Category: category,
		Cadence: subdomain.CadenceMonthly, Amount: p.Amount, Currency: f.currency, CardID: p.CardID,
		IsTrial: true, Confidence: activeTrialConfidence,
		Trial: &Trial{
			Active: true, DurationDays: length, ProbeAmount: p.Amount, Refunded: true,
			StartDate: start, ExpectedPaidStart: paidStart,
		},
		FirstSeen: start, LastSeen: start, NextExpected: paidStart, PaymentsCount: 0,
		Charges: toCharges(probes, true),
	}
	c.Explanation = explain(c, f)
	return c
}

// ---- уверенность -----------------------------------------------------------------

// confidence - оценка 0..1 по четырём признакам: число платежей, покрытие слотов, точность дат,
// стабильность суммы. Для месячного ряда из 6+ платежей без пропусков и шума - близко к 1;
// три платежа с заметным шумом ниже порога MinConfidence.
func confidence(fit seriesFit, am amountModel) float64 {
	var nScore float64
	switch fit.spec.cadence {
	case subdomain.CadenceWeekly:
		nScore = math.Min(1, float64(fit.n)/12)
	case subdomain.CadenceYearly:
		nScore = math.Min(1, float64(fit.n-1)/2)
	default:
		nScore = math.Min(1, float64(fit.n)/6)
	}
	dateScore := 1 - float64(fit.maxDev)/float64(fit.spec.tolerance+1)
	ampScore := 1 - math.Min(1, am.cv/0.10)
	v := 0.35*nScore + 0.25*fit.coverage + 0.15*dateScore + 0.25*ampScore
	return round3(math.Max(0, math.Min(0.99, v)))
}

func round3(v float64) float64 { return math.Round(v*1000) / 1000 }

// ---- вспомогательные -------------------------------------------------------------

func (d *detector) excluded(category string) bool {
	for _, c := range d.cfg.ExcludedCategories {
		if category != "" && strings.EqualFold(c, category) {
			return true
		}
	}
	return false
}

func toCharges(txs []txdomain.Transaction, probe bool) []Charge {
	out := make([]Charge, len(txs))
	for i, t := range txs {
		out[i] = Charge{TransactionID: t.ID, CardID: t.CardID, Date: dateOnly(t.TransactionDate),
			Amount: t.Amount, Currency: t.Currency, TrialProbe: probe}
	}
	return out
}

// dominantCategory - самая частая непустая категория операций.
func dominantCategory(txs []txdomain.Transaction) string {
	counts := map[string]int{}
	for _, t := range txs {
		if t.Category != nil && *t.Category != "" {
			counts[*t.Category]++
		}
	}
	best, bestN := "", 0
	for c, n := range counts {
		if n > bestN || (n == bestN && c < best) {
			best, bestN = c, n
		}
	}
	return best
}

// dominantCard - карта, с которой списывали чаще всего (при равенстве - с меньшим UUID).
func dominantCard(txs []txdomain.Transaction) uuid.UUID {
	counts := map[uuid.UUID]int{}
	for _, t := range txs {
		counts[t.CardID]++
	}
	var best uuid.UUID
	bestN := 0
	for c, n := range counts {
		if n > bestN || (n == bestN && c.String() < best.String()) {
			best, bestN = c, n
		}
	}
	return best
}

// displayName - название для показа: самое частое написание; при равенстве - со строчными буквами
// (не КАПС), затем короче, затем по алфавиту.
func displayName(names map[string]int) string {
	list := sortedNames(names)
	best := list[0]
	rank := func(n string) (int, bool, int) { return names[n], n != strings.ToUpper(n), -len(n) }
	for _, n := range list[1:] {
		c1, m1, l1 := rank(n)
		c2, m2, l2 := rank(best)
		switch {
		case c1 != c2:
			if c1 > c2 {
				best = n
			}
		case m1 != m2:
			if m1 {
				best = n
			}
		case l1 > l2:
			best = n
		}
	}
	return best
}

func sortedNames(names map[string]int) []string {
	out := make([]string, 0, len(names))
	for n := range names {
		out = append(out, n)
	}
	sort.Strings(out)
	return out
}
