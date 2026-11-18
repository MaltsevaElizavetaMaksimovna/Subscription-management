package detector

import (
	"math"
	"sort"
	"time"

	subdomain "subscriptions_analyze/internal/subscriptions/domain"
)

// cadenceSpec - параметры проверки одной периодичности.
type cadenceSpec struct {
	cadence     subdomain.Cadence
	periodDays  float64 // средняя длина периода (для округления номера слота)
	tolerance   int     // допустимое отклонение даты от сетки, дней
	minCharges  int     // минимум платежей
	minCoverage float64 // доля заполненных слотов между первым и последним платежом
	// relaxedMin - минимум платежей для «мягкой» проверки непротиворечивости (склейка фрагментов).
	// Для недельной сетки он выше: допуск ±2 дня из 7 пропускает слишком много случайных дат.
	relaxedMin int
}

var cadenceSpecs = []cadenceSpec{
	{subdomain.CadenceMonthly, 30.436875, 5, 3, 0.70, 2},
	{subdomain.CadenceWeekly, 7, 2, 4, 0.70, 5},
	{subdomain.CadenceYearly, 365.25, 7, 2, 0.70, 2},
}

// seriesFit - результат подбора сетки одной периодичности к набору дат.
type seriesFit struct {
	spec cadenceSpec
	good bool // платежей достаточно, отклонения в допуске, покрытие достаточное
	// consistent - даты не противоречат сетке (нет двух платежей в одном слоте, отклонения в допуске),
	// покрытие и минимум платежей не проверяются.
	consistent bool
	n          int
	slots      int
	coverage   float64
	maxDev     int
	// nextExpected - ожидаемая дата следующего платежа (слот после последнего с учётом сдвига сетки).
	nextExpected time.Time
}

func (f seriesFit) missed() int { return f.slots - f.n }

// gridDate - дата слота k сетки с якорем anchor.
func gridDate(c subdomain.Cadence, anchor time.Time, k int) time.Time {
	switch c {
	case subdomain.CadenceWeekly:
		return anchor.AddDate(0, 0, 7*k)
	case subdomain.CadenceYearly:
		return addMonthsClamped(anchor, 12*k)
	default:
		return addMonthsClamped(anchor, k)
	}
}

// fitCadence подбирает сетку заданной периодичности к датам (по возрастанию, один платёж на дату не
// обязателен). Якорем пробуется каждая дата: берётся вариант с наименьшим максимальным отклонением.
// Два платежа в одном слоте или слот с отклонением больше допуска делают ряд негодным.
func fitCadence(dates []time.Time, spec cadenceSpec) seriesFit {
	best := seriesFit{spec: spec, n: len(dates), maxDev: math.MaxInt32}
	if len(dates) < 2 {
		return best
	}
	for a := range dates {
		anchor := dates[a]
		ks := make([]int, len(dates))
		valid := true
		for i, d := range dates {
			ks[i] = int(math.Round(float64(daysBetween(anchor, d)) / spec.periodDays))
			if i > 0 && ks[i] <= ks[i-1] {
				valid = false // два платежа в одном слоте
				break
			}
		}
		if !valid {
			continue
		}
		res := make([]int, len(dates))
		for i, d := range dates {
			res[i] = daysBetween(gridDate(spec.cadence, anchor, ks[i]), d)
		}
		shift := median(res)
		maxDev := 0
		for _, r := range res {
			maxDev = max(maxDev, abs(r-shift))
		}
		if maxDev >= best.maxDev {
			continue
		}
		slots := ks[len(ks)-1] - ks[0] + 1
		best = seriesFit{
			spec: spec, n: len(dates), slots: slots, coverage: float64(len(dates)) / float64(slots),
			maxDev:       maxDev,
			nextExpected: gridDate(spec.cadence, anchor, ks[len(ks)-1]+1).AddDate(0, 0, shift),
		}
	}
	best.consistent = best.slots > 0 && best.n >= spec.relaxedMin && best.maxDev <= spec.tolerance
	best.good = best.consistent && best.n >= spec.minCharges && best.coverage >= spec.minCoverage
	return best
}

// bestConsistent - периодичность, которой даты не противоречат (лучшая по покрытию), и найдена ли она.
func bestConsistent(dates []time.Time) (seriesFit, bool) {
	var best seriesFit
	found := false
	for _, spec := range cadenceSpecs {
		f := fitCadence(dates, spec)
		if !f.consistent {
			continue
		}
		if !found || f.coverage > best.coverage || (f.coverage == best.coverage && f.maxDev < best.maxDev) {
			best, found = f, true
		}
	}
	return best, found
}

// bestFit перебирает периодичности и возвращает лучшую: годные раньше негодных, затем по покрытию
// и меньшему отклонению.
func bestFit(dates []time.Time) seriesFit {
	var best seriesFit
	first := true
	for _, spec := range cadenceSpecs {
		f := fitCadence(dates, spec)
		if first || betterFit(f, best) {
			best, first = f, false
		}
	}
	return best
}

func betterFit(a, b seriesFit) bool {
	if a.good != b.good {
		return a.good
	}
	if a.coverage != b.coverage {
		return a.coverage > b.coverage
	}
	return a.maxDev < b.maxDev
}

// ---- даты ------------------------------------------------------------------

func dateOnly(t time.Time) time.Time {
	t = t.UTC()
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}

func daysBetween(a, b time.Time) int { return int(math.Round(b.Sub(a).Hours() / 24)) }

func floorDiv(a, b int) int {
	q := a / b
	if a%b != 0 && (a < 0) != (b < 0) {
		q--
	}
	return q
}

// addMonthsClamped сдвигает дату на n месяцев, сохраняя день месяца опорной даты и прижимая его
// к концу короткого месяца (31 января + 1 месяц = 28/29 февраля).
func addMonthsClamped(t time.Time, n int) time.Time {
	m := int(t.Month()) - 1 + n
	y := t.Year() + floorDiv(m, 12)
	month := time.Month(m-12*floorDiv(m, 12)) + 1
	last := time.Date(y, month+1, 0, 0, 0, 0, 0, time.UTC).Day()
	return time.Date(y, month, min(t.Day(), last), 0, 0, 0, 0, time.UTC)
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

// median - медиана целых (для чётного числа - нижняя из двух средних).
func median(xs []int) int {
	c := append([]int(nil), xs...)
	sort.Ints(c)
	return c[(len(c)-1)/2]
}
