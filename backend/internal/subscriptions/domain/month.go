package domain

import (
	"sort"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

// MonthKind - вид записи в истории за месяц.
type MonthKind string

const (
	// MonthKindCharged - совершённое списание из истории.
	MonthKindCharged MonthKind = "charged"
	// MonthKindOverdue - ожидаемое списание, которое не поступило.
	MonthKindOverdue MonthKind = "overdue"
)

// MonthItem - строка истории за месяц.
type MonthItem struct {
	HistoryID      *uuid.UUID // id записи истории; nil у overdue
	SubscriptionID uuid.UUID
	Title          string
	MerchantIcon   *string
	Kind           MonthKind
	Date           time.Time
	Amount         decimal.Decimal
	Currency       string
	CardID         *uuid.UUID
	CardLast4      string // последние 4 цифры, сохранённые в подписке (запасной вариант, если карты нет в списке)
}

// MonthSummary - суммы за месяц по одной валюте.
type MonthSummary struct {
	Currency string
	Spent    decimal.Decimal // сумма charged
	Upcoming decimal.Decimal // ожидаемые списания до конца месяца (для прошедших месяцев - 0)
	Overdue  decimal.Decimal // сумма просроченных
}

// MonthHistory - результат BuildMonthHistory.
type MonthHistory struct {
	Items   []MonthItem
	Summary []MonthSummary
}

// BuildMonthHistory собирает историю за месяц (month - любой день нужного месяца) по подпискам
// и совершённым списаниям (charges). Вызывающий передаёт только активные подписки и только списания,
// которые считаются списаниями: COMPLETED + DEBIT либо ручные записи, без corrected. Списания должны
// покрывать месяц с запасом SkippedGraceDays дней с обеих сторон - они нужны для проверки окна.
//
// Правила:
//   - charged: списание с датой внутри месяца;
//   - overdue: ожидаемая дата расписания (ExpectedDates) раньше, чем today - SkippedGraceDays, и в окне
//     ±SkippedGraceDays дней от неё у подписки нет списания (та же граница, что у статуса skipped);
//     даты раньше first_seen_date подписки не считаются;
//   - upcoming (только в summary): остальные ожидаемые даты месяца без списания в окне; для месяца,
//     целиком лежащего в прошлом, upcoming = 0;
//   - cardID != nil: charged - по карте списания (если у записи карты нет, то по карте подписки),
//     overdue/upcoming - по карте подписки.
//
// Items отсортированы по дате, затем по названию и виду.
func BuildMonthHistory(subs []Subscription, charges []AmountHistory, month, today time.Time, cardID *uuid.UUID) MonthHistory {
	today = dateOnly(today)
	start := time.Date(month.Year(), month.Month(), 1, 0, 0, 0, 0, time.UTC)
	end := start.AddDate(0, 1, -1)
	monthIsPast := end.Before(today)
	overdueBefore := today.AddDate(0, 0, -SkippedGraceDays)

	bySub := make(map[uuid.UUID][]AmountHistory, len(subs))
	for _, c := range charges {
		bySub[c.SubscriptionID] = append(bySub[c.SubscriptionID], c)
	}
	sameCard := func(id *uuid.UUID) bool { return cardID == nil || (id != nil && *id == *cardID) }

	var items []MonthItem
	sums := map[string]*MonthSummary{}
	sum := func(cur string) *MonthSummary {
		if sums[cur] == nil {
			sums[cur] = &MonthSummary{Currency: cur}
		}
		return sums[cur]
	}

	for _, sub := range subs {
		list := bySub[sub.ID]
		for _, c := range list {
			d := dateOnly(c.ChargedAt)
			if d.Before(start) || d.After(end) {
				continue
			}
			eff := c.CardID
			if eff == nil {
				eff = sub.CardID
			}
			if !sameCard(eff) {
				continue
			}
			id := c.ID
			items = append(items, MonthItem{
				HistoryID: &id, SubscriptionID: sub.ID, Title: sub.DisplayTitle(), MerchantIcon: sub.MerchantIcon,
				Kind: MonthKindCharged, Date: d, Amount: c.Amount, Currency: c.Currency,
				CardID: eff, CardLast4: derefStr(sub.CardLast4),
			})
			s := sum(c.Currency)
			s.Spent = s.Spent.Add(c.Amount)
		}

		if !sameCard(sub.CardID) {
			continue
		}
		first := dateOnly(sub.FirstSeenDate)
		for _, d := range ExpectedDates(sub.NextExpectedDate, sub.Cadence, start, end) {
			if d.Before(first) || hasChargeNear(list, d) {
				continue
			}
			s := sum(sub.Currency)
			switch {
			case d.Before(overdueBefore):
				items = append(items, MonthItem{
					SubscriptionID: sub.ID, Title: sub.DisplayTitle(), MerchantIcon: sub.MerchantIcon,
					Kind: MonthKindOverdue, Date: d, Amount: sub.TypicalAmount, Currency: sub.Currency,
					CardID: sub.CardID, CardLast4: derefStr(sub.CardLast4),
				})
				s.Overdue = s.Overdue.Add(sub.TypicalAmount)
			case !monthIsPast:
				s.Upcoming = s.Upcoming.Add(sub.TypicalAmount)
			}
		}
	}

	sort.SliceStable(items, func(i, j int) bool {
		a, b := items[i], items[j]
		if !a.Date.Equal(b.Date) {
			return a.Date.Before(b.Date)
		}
		if a.Title != b.Title {
			return a.Title < b.Title
		}
		return a.Kind < b.Kind
	})
	summary := make([]MonthSummary, 0, len(sums))
	for _, s := range sums {
		summary = append(summary, *s)
	}
	sort.Slice(summary, func(i, j int) bool { return summary[i].Currency < summary[j].Currency })
	if items == nil {
		items = []MonthItem{}
	}
	return MonthHistory{Items: items, Summary: summary}
}

// hasChargeNear - есть ли списание в окне ±SkippedGraceDays дней от d.
func hasChargeNear(charges []AmountHistory, d time.Time) bool {
	lo, hi := d.AddDate(0, 0, -SkippedGraceDays), d.AddDate(0, 0, SkippedGraceDays)
	for _, c := range charges {
		cd := dateOnly(c.ChargedAt)
		if !cd.Before(lo) && !cd.After(hi) {
			return true
		}
	}
	return false
}

func derefStr(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
