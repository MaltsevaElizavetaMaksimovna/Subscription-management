package domain

import (
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	subdomain "subscriptions_analyze/internal/subscriptions/domain"
)

const dateLayout = "2006-01-02"

// DedupKey строит ключ дедупликации «тип:ссылка:дата». ref - id подписки либо, для уведомлений без
// подписки, id запуска поиска; date - дата события (для списаний - ожидаемая дата, для остальных - день события).
func DedupKey(t Type, ref uuid.UUID, date time.Time) string {
	return fmt.Sprintf("%s:%s:%s", t, ref, date.UTC().Format(dateLayout))
}

var currencySymbols = map[string]string{"RUB": "₽", "USD": "$", "EUR": "€", "GBP": "£"}

// FormatMoney форматирует сумму для текста уведомления: «799 ₽», «299,5 ₽», «5 $», «100 CHF».
func FormatMoney(amount decimal.Decimal, currency string) string {
	s := strings.ReplaceAll(amount.Round(2).String(), ".", ",")
	if sym, ok := currencySymbols[strings.ToUpper(currency)]; ok {
		return s + " " + sym
	}
	return s + " " + currency
}

func cadenceText(c subdomain.Cadence) string {
	switch c {
	case subdomain.CadenceWeekly:
		return "в неделю"
	case subdomain.CadenceYearly:
		return "в год"
	}
	return "в месяц"
}

func daysText(n int) string {
	switch n {
	case 0:
		return "сегодня"
	case 1:
		return "завтра"
	}
	return fmt.Sprintf("через %d дн.", n)
}

// PriceIncreaseEvent - рост цены подписки: «Netflix подорожал: 699 → 799 ₽».
func PriceIncreaseEvent(sub subdomain.Subscription, oldAmount decimal.Decimal, day time.Time) Event {
	id := sub.ID
	old := strings.ReplaceAll(oldAmount.Round(2).String(), ".", ",")
	return Event{
		UserID: sub.UserID, SubscriptionID: &id, Type: TypePriceIncrease,
		DedupKey: DedupKey(TypePriceIncrease, sub.ID, day),
		Title:    "Изменение цены",
		Body:     fmt.Sprintf("%s подорожал: %s → %s", sub.DisplayTitle(), old, FormatMoney(sub.TypicalAmount, sub.Currency)),
	}
}

// NewFindingEvent - найденные подписки. Одна - уведомление о ней (с subscription_id), несколько - одно
// общее без subscription_id (иначе привязка карты засыпала бы пользователя push). runID нужен для ключа
// общего уведомления: два поиска в один день не должны подавлять друг друга. Пустой список - ok=false.
func NewFindingEvent(userID, runID uuid.UUID, found []subdomain.Subscription, day time.Time) (Event, bool) {
	switch len(found) {
	case 0:
		return Event{}, false
	case 1:
		s := found[0]
		id := s.ID
		return Event{
			UserID: userID, SubscriptionID: &id, Type: TypeNewFinding,
			DedupKey: DedupKey(TypeNewFinding, s.ID, day),
			Title:    "Новая подписка",
			Body: fmt.Sprintf("Нашли подписку «%s»: %s %s", s.DisplayTitle(),
				FormatMoney(s.TypicalAmount, s.Currency), cadenceText(s.Cadence)),
		}, true
	}
	return Event{
		UserID: userID, Type: TypeNewFinding,
		DedupKey: DedupKey(TypeNewFinding, runID, day),
		Title:    "Найдены подписки",
		Body:     fmt.Sprintf("Найдено подписок: %d. Проверьте и подтвердите их", len(found)),
	}, true
}

// Окна ежедневных уведомлений (в днях).
const (
	// UpcomingChargeDays: уведомлять о списании сегодня и завтра (одно уведомление на ожидаемую дату).
	UpcomingChargeDays = 1
	// TrialEndingDays: уведомлять об окончании пробного периода за 2 дня, за 1 день и в день окончания.
	TrialEndingDays = 2
	// MissedChargeMaxDays: о пропущенном списании сообщаем, пока с ожидаемой даты прошло не больше стольких
	// дней (то есть на 4-10 день просрочки: первые SkippedGraceDays дней - ещё «опаздывает»). О давних
	// пропусках не напоминаем.
	MissedChargeMaxDays = 10
)

func dateOnly(t time.Time) time.Time {
	y, m, d := t.UTC().Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

// DailyEvents возвращает уведомления по подписке на дату today: скорое списание, окончание пробного периода,
// пропущенное списание. Только для подтверждённых (active) подписок. Ключ каждого события содержит ожидаемую
// дату списания, поэтому повторные запуски в течение дней окна ничего не дублируют.
func DailyEvents(sub subdomain.Subscription, today time.Time) []Event {
	if sub.State != subdomain.StateActive {
		return nil
	}
	today = dateOnly(today)
	next := dateOnly(sub.NextExpectedDate)
	days := int(next.Sub(today).Hours() / 24) // >0: в будущем, <0: просрочено
	id := sub.ID
	ev := func(t Type, title, body string) []Event {
		return []Event{{UserID: sub.UserID, SubscriptionID: &id, Type: t, DedupKey: DedupKey(t, sub.ID, next), Title: title, Body: body}}
	}
	name := sub.DisplayTitle()

	switch {
	case sub.IsTrial:
		if days >= 0 && days <= TrialEndingDays {
			return ev(TypeTrialEnding, "Пробный период заканчивается",
				fmt.Sprintf("Пробный период «%s» заканчивается %s", name, daysText(days)))
		}
	case days >= 0 && days <= UpcomingChargeDays:
		return ev(TypeUpcomingCharge, "Скорое списание",
			fmt.Sprintf("%s: %s спишется %s", name, FormatMoney(sub.TypicalAmount, sub.Currency), daysText(days)))
	case sub.DisplayStatus(today) == subdomain.StatusSkipped && -days <= MissedChargeMaxDays:
		return ev(TypeMissedCharge, "Пропущенное списание",
			fmt.Sprintf("%s: списание от %s не поступило", name, next.Format("02.01")))
	}
	return nil
}
