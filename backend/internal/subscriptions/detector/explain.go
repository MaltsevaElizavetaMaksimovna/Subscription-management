package detector

import (
	"fmt"
	"strings"
	"time"

	"github.com/shopspring/decimal"

	subdomain "subscriptions_analyze/internal/subscriptions/domain"
)

var currencySigns = map[string]string{"RUB": "₽", "USD": "$", "EUR": "€", "GBP": "£"}

// explain строит текст для пользователя: почему это похоже на подписку. Текст короткий и без
// технических подробностей (для поля explanation).
func explain(c *Candidate, f *fragment) string {
	cur := c.Currency
	if s, ok := currencySigns[cur]; ok {
		cur = s
	}
	money := func(d decimal.Decimal) string { return fmtMoney(d) + "\u00a0" + cur }

	if c.Trial != nil && c.Trial.Active {
		t := c.Trial
		return fmt.Sprintf("Тестовое списание %s с возвратом %s - похоже на пробный период. "+
			"Первое платное списание ожидается около %s (срок пробного периода определён ориентировочно).",
			money(t.ProbeAmount), fmtDate(t.StartDate), fmtDate(t.ExpectedPaidStart))
	}

	var b strings.Builder
	fmt.Fprintf(&b, "Регулярные списания «%s»: %s по %s, %s с %s по %s.",
		c.MerchantName, cadencePhrase(c.Cadence), money(c.Amount),
		plural(c.PaymentsCount, "платёж", "платежа", "платежей"), fmtDate(regularFirst(c)), fmtDate(c.LastSeen))
	if c.PreviousAmount != nil && c.PreviousAmount.Sign() > 0 {
		pct := c.Amount.Sub(*c.PreviousAmount).Div(*c.PreviousAmount).Mul(decimal.NewFromInt(100)).Round(0)
		fmt.Fprintf(&b, " Цена выросла с %s до %s (+%s %%).", fmtMoney(*c.PreviousAmount), money(c.Amount), pct.String())
	}
	if c.Trial != nil {
		t := c.Trial
		fmt.Fprintf(&b, " Перед первым платежом был пробный период %s (тестовое списание %s%s).",
			plural(t.DurationDays, "день", "дня", "дней"), money(t.ProbeAmount), map[bool]string{true: ", возвращено"}[t.Refunded])
	}
	if c.MissedCount > 0 {
		fmt.Fprintf(&b, " Пропущено платежей: %d.", c.MissedCount)
	}
	if len(c.MerchantNames) > 1 {
		fmt.Fprintf(&b, " Получатель записан по-разному (%s).", plural(len(c.MerchantNames), "вариант", "варианта", "вариантов"))
	}
	return b.String()
}

// regularFirst - дата первого регулярного платежа (без тестового списания).
func regularFirst(c *Candidate) time.Time {
	for _, ch := range c.Charges {
		if !ch.TrialProbe {
			return ch.Date
		}
	}
	return c.FirstSeen
}

func cadencePhrase(c subdomain.Cadence) string {
	switch c {
	case subdomain.CadenceWeekly:
		return "каждую неделю"
	case subdomain.CadenceYearly:
		return "каждый год"
	default:
		return "каждый месяц"
	}
}

// fmtMoney - сумма без лишних нулей, десятичная запятая: 999, 299,5.
func fmtMoney(d decimal.Decimal) string {
	s := d.StringFixed(2)
	s = strings.TrimSuffix(s, ".00")
	if strings.Contains(s, ".") {
		s = strings.TrimRight(s, "0")
	}
	return strings.Replace(s, ".", ",", 1)
}

func fmtDate(t time.Time) string { return t.Format("02.01.2006") }

// plural - число с существительным в нужной форме: 1 платёж, 2 платежа, 5 платежей.
func plural(n int, one, few, many string) string {
	m100, m10 := n%100, n%10
	switch {
	case m100 >= 11 && m100 <= 14:
		return fmt.Sprintf("%d %s", n, many)
	case m10 == 1:
		return fmt.Sprintf("%d %s", n, one)
	case m10 >= 2 && m10 <= 4:
		return fmt.Sprintf("%d %s", n, few)
	}
	return fmt.Sprintf("%d %s", n, many)
}
