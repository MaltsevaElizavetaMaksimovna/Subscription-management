package domain

import "time"

// maxScheduleSteps - предохранитель от бесконечного цикла при некорректных данных.
const maxScheduleSteps = 5000

// ExpectedDates возвращает ожидаемые даты списаний в диапазоне [from, to] (включительно, по возрастанию).
//
// Расписание строится от опорной даты anchor (next_expected_date) шагом периодичности в обе стороны.
// Шаг считается от опорной даты, а не накопительно: месячный и годовой шаг сохраняет «якорный» день
// и прижимается к концу короткого месяца (31 января -> 28/29 февраля -> 31 марта, 29 февраля -> 28 февраля).
// Недельный шаг - ровно 7 дней. Для неизвестной периодичности возвращается nil.
func ExpectedDates(anchor time.Time, cadence Cadence, from, to time.Time) []time.Time {
	anchor, from, to = dateOnly(anchor), dateOnly(from), dateOnly(to)
	if to.Before(from) {
		return nil
	}
	// nth - n-я дата расписания (n может быть отрицательным).
	var nth func(n int) time.Time
	var start int // индекс, с которого заведомо не пропустим from
	switch cadence {
	case CadenceWeekly:
		nth = func(n int) time.Time { return anchor.AddDate(0, 0, 7*n) }
		start = floorDiv(daysBetween(anchor, from), 7)
	case CadenceMonthly:
		nth = func(n int) time.Time { return addMonthsClamped(anchor, n) }
		start = monthsBetween(anchor, from) - 1
	case CadenceYearly:
		nth = func(n int) time.Time { return addMonthsClamped(anchor, 12*n) }
		start = from.Year() - anchor.Year() - 1
	default:
		return nil
	}
	var out []time.Time
	for i, n := 0, start; i < maxScheduleSteps; i, n = i+1, n+1 {
		d := nth(n)
		if d.After(to) {
			break
		}
		if !d.Before(from) {
			out = append(out, d)
		}
	}
	return out
}

func daysBetween(a, b time.Time) int { return int(b.Sub(a).Hours() / 24) }

func monthsBetween(a, b time.Time) int {
	return (b.Year()-a.Year())*12 + int(b.Month()) - int(a.Month())
}

// floorDiv - целочисленное деление с округлением вниз (для отрицательных чисел тоже).
func floorDiv(a, b int) int {
	q := a / b
	if a%b != 0 && (a < 0) != (b < 0) {
		q--
	}
	return q
}

// addMonthsClamped сдвигает дату на n месяцев, сохраняя день месяца опорной даты (прижимая к концу месяца).
func addMonthsClamped(t time.Time, n int) time.Time {
	m := int(t.Month()) - 1 + n
	y := t.Year() + floorDiv(m, 12)
	month := time.Month(m-12*floorDiv(m, 12)) + 1
	last := time.Date(y, month+1, 0, 0, 0, 0, 0, time.UTC).Day()
	return time.Date(y, month, min(t.Day(), last), 0, 0, 0, 0, time.UTC)
}
