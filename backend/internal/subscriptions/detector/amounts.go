package detector

import (
	"math"
	"sort"

	"github.com/shopspring/decimal"

	subdomain "subscriptions_analyze/internal/subscriptions/domain"
)

// amountModel - вывод о суммах ряда платежей.
type amountModel struct {
	ok bool
	// current - текущая сумма; previous - прежняя, если цена выросла на ступень.
	current  decimal.Decimal
	previous *decimal.Decimal
	// decreased - цена снизилась (previous не заполняется: «рост цены» только вверх).
	decreased bool
	// cv - коэффициент вариации внутри текущего уровня (для оценки уверенности).
	cv float64
}

// Параметры поиска ступени цены.
const (
	segmentTightness = 0.06 // разброс внутри уровня вокруг его медианы
	stepShiftWeekly  = 0.10 // минимальная ступень для недельных и месячных рядов
	stepShiftYearly  = 0.04 // для годовых (платежей мало, цена меняется редко и мало)
)

// analyzeAmounts оценивает суммы платежей (по порядку дат):
//
//  1. ступень цены: ряд делится на два уровня, внутри каждого разброс небольшой, а уровни различаются
//     не меньше порога (для месячных и недельных рядов на каждом уровне минимум 2 платежа - так шум
//     ±5 % не принимается за изменение цены; для годовых хватает одного);
//  2. иначе все суммы должны лежать в пределах tol от медианы.
//
// Иначе ряд не подписка (суммы слишком разные).
func analyzeAmounts(amounts []decimal.Decimal, cad subdomain.Cadence, tol float64) amountModel {
	if len(amounts) == 0 {
		return amountModel{}
	}
	minSeg, minShift := 2, stepShiftWeekly
	if cad == subdomain.CadenceYearly {
		minSeg, minShift = 1, stepShiftYearly
	}
	for s := minSeg; s+minSeg <= len(amounts); s++ {
		pre, post := amounts[:s], amounts[s:]
		mp, ms := medianDec(pre), medianDec(post)
		if !tight(pre, mp, segmentTightness) || !tight(post, ms, segmentTightness) {
			continue
		}
		shift := ms.Sub(mp).Div(mp).InexactFloat64()
		switch {
		case shift >= minShift:
			prev := mp
			return amountModel{ok: true, current: ms, previous: &prev, cv: cv(post)}
		case shift <= -minShift:
			return amountModel{ok: true, current: ms, decreased: true, cv: cv(post)}
		}
	}
	m := medianDec(amounts)
	if !tight(amounts, m, tol) {
		return amountModel{}
	}
	return amountModel{ok: true, current: m, cv: cv(amounts)}
}

// tight - все суммы в пределах tol от центра.
func tight(xs []decimal.Decimal, center decimal.Decimal, tol float64) bool {
	if center.Sign() <= 0 {
		return false
	}
	for _, x := range xs {
		if math.Abs(x.Sub(center).Div(center).InexactFloat64()) > tol {
			return false
		}
	}
	return true
}

// medianDec - медиана сумм (для чётного числа - нижняя из двух средних, то есть реальная сумма платежа).
func medianDec(xs []decimal.Decimal) decimal.Decimal {
	c := append([]decimal.Decimal(nil), xs...)
	sort.Slice(c, func(i, j int) bool { return c[i].LessThan(c[j]) })
	return c[(len(c)-1)/2]
}

// cv - коэффициент вариации (стандартное отклонение / среднее).
func cv(xs []decimal.Decimal) float64 {
	if len(xs) < 2 {
		return 0
	}
	var sum float64
	f := make([]float64, len(xs))
	for i, x := range xs {
		f[i] = x.InexactFloat64()
		sum += f[i]
	}
	mean := sum / float64(len(f))
	if mean == 0 {
		return 0
	}
	var sq float64
	for _, v := range f {
		sq += (v - mean) * (v - mean)
	}
	return math.Sqrt(sq/float64(len(f))) / mean
}
