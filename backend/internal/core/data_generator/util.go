package datagenerator

import (
	"math"
	"math/rand/v2"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

// ---- даты ----------------------------------------------------------------

func daysBetween(a, b time.Time) int { return int(b.Sub(a) / (24 * time.Hour)) }

func fmtDate(t time.Time) string { return t.Format("2006-01-02") }

func daysIn(year int, month time.Month) int {
	return time.Date(year, month+1, 0, 0, 0, 0, 0, time.UTC).Day()
}

// addMonths сдвигает дату на n месяцев, сохраняя «якорный» день месяца (31 → 28/29/30).
func addMonths(t time.Time, n int) time.Time {
	m := int(t.Month()) - 1 + n
	y := t.Year() + m/12
	m %= 12
	month := time.Month(m + 1)
	return time.Date(y, month, min(t.Day(), daysIn(y, month)), 0, 0, 0, 0, time.UTC)
}

func addYears(t time.Time, n int) time.Time {
	y := t.Year() + n
	return time.Date(y, t.Month(), min(t.Day(), daysIn(y, t.Month())), 0, 0, 0, 0, time.UTC)
}

// monthlyDates — first, first+1 мес, ... не позже end.
func monthlyDates(first, end time.Time) []time.Time {
	var out []time.Time
	for i := 0; ; i++ {
		d := addMonths(first, i)
		if d.After(end) {
			return out
		}
		out = append(out, d)
	}
}

func weeklyDates(first, end time.Time) []time.Time {
	var out []time.Time
	for d := first; !d.After(end); d = d.AddDate(0, 0, 7) {
		out = append(out, d)
	}
	return out
}

func yearlyDates(first, end time.Time) []time.Time {
	var out []time.Time
	for i := 0; ; i++ {
		d := addYears(first, i)
		if d.After(end) {
			return out
		}
		out = append(out, d)
	}
}

// ---- деньги --------------------------------------------------------------

func dec(i int64) decimal.Decimal { return decimal.NewFromInt(i) }

func money(d decimal.Decimal) string { return d.StringFixed(2) }

// roundTo округляет до ближайшего кратного step (в единицах валюты).
func roundTo(d decimal.Decimal, step int64) decimal.Decimal {
	return d.Div(dec(step)).Round(0).Mul(dec(step))
}

func amountStep(base decimal.Decimal) int64 {
	if base.GreaterThanOrEqual(dec(300)) {
		return 10
	}
	return 1
}

// uniformAround — base * (1 ± a), равномерно, с округлением.
func uniformAround(rng *rand.Rand, base decimal.Decimal, a float64, step int64) decimal.Decimal {
	f := 1 + a*(2*rng.Float64()-1)
	d := roundTo(base.Mul(decimal.NewFromFloat(f)), step)
	if d.Sign() <= 0 {
		return dec(step)
	}
	return d
}

// lognormal — сильно изменчивая сумма вокруг base (медиана ≈ base).
func lognormal(rng *rand.Rand, base decimal.Decimal, sigma float64, step int64) decimal.Decimal {
	f := math.Exp(sigma * rng.NormFloat64())
	d := roundTo(base.Mul(decimal.NewFromFloat(f)), step)
	if d.LessThan(dec(step)) {
		return dec(step)
	}
	return d
}

// ---- RNG и идентификаторы --------------------------------------------------

// randReader превращает *rand.Rand в io.Reader для uuid.NewRandomFromReader,
// чтобы UUID тоже были воспроизводимы по seed.
type randReader struct{ r *rand.Rand }

func (r randReader) Read(p []byte) (int, error) {
	for i := 0; i < len(p); i += 8 {
		v := r.r.Uint64()
		for j := 0; j < 8 && i+j < len(p); j++ {
			p[i+j] = byte(v >> (8 * j))
		}
	}
	return len(p), nil
}

func newID(r randReader) uuid.UUID {
	id, err := uuid.NewRandomFromReader(r)
	if err != nil { // randReader не возвращает ошибок
		panic(err)
	}
	return id
}

func intIn(rng *rand.Rand, lo, hi int) int { return lo + rng.IntN(hi-lo+1) }

func clamp(v, lo, hi int) int { return max(lo, min(hi, v)) }
