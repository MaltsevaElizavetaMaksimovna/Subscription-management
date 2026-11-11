package domain

import "time"

const (
	// SkippedGraceDays — сколько дней после ожидаемой даты списание ещё считается «опаздывающим»,
	// а не пропущенным.
	SkippedGraceDays = 3
	// UpcomingWindowDays — за сколько дней до ожидаемой даты оплата считается «предстоящей».
	UpcomingWindowDays = 7
)

// DisplayTitle — название для показа: заданное пользователем, иначе название получателя.
func (s Subscription) DisplayTitle() string {
	if s.Title != nil && *s.Title != "" {
		return *s.Title
	}
	return s.MerchantName
}

func dateOnly(t time.Time) time.Time {
	y, m, d := t.UTC().Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

// DisplayStatus вычисляет отображаемый статус на дату today (порядок проверок важен):
//
//  1. skipped  — ожидаемая дата списания прошла больше чем на SkippedGraceDays дней;
//  2. trial    — подписка помечена как пробный период;
//  3. upcoming — до ожидаемого списания не больше UpcomingWindowDays дней (или оно сегодня/чуть просрочено);
//  4. paid     — иначе: текущий период оплачен, следующее списание не скоро.
func (s Subscription) DisplayStatus(today time.Time) Status {
	today = dateOnly(today)
	next := dateOnly(s.NextExpectedDate)
	switch {
	case next.Before(today.AddDate(0, 0, -SkippedGraceDays)):
		return StatusSkipped
	case s.IsTrial:
		return StatusTrial
	case !next.After(today.AddDate(0, 0, UpcomingWindowDays)):
		return StatusUpcoming
	default:
		return StatusPaid
	}
}
