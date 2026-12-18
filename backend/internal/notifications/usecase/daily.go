package usecase

import (
	"context"
	"log/slog"
	"time"

	"subscriptions_analyze/internal/notifications/domain"
	"subscriptions_analyze/internal/platform/clock"
	subdomain "subscriptions_analyze/internal/subscriptions/domain"
)

// SubscriptionSource отдаёт подтверждённые подписки пользователей, у которых есть активные FCM-токены.
type SubscriptionSource interface {
	ListActiveWithDevices(ctx context.Context) ([]subdomain.Subscription, error)
}

// DeliveryRetention - сколько хранится журнал доставки (хватает для дедупликации ключей с датой).
const DeliveryRetention = 90 * 24 * time.Hour

// DailyJob - ежедневная задача: скорое списание, пропущенное списание, окончание пробного периода.
type DailyJob struct {
	Source     SubscriptionSource
	Dispatcher *Dispatcher
	Deliveries domain.DeliveryRepository
	Clock      clock.Clock
	Log        *slog.Logger
	// Hour - с какого часа (UTC) запускать задачу в течение суток.
	Hour int

	lastRun time.Time // день последнего успешного запуска (в памяти процесса)
}

// DailyStats - итог одного запуска.
type DailyStats struct {
	Subscriptions int
	Events        int
	Sent          int
}

func (j *DailyJob) log() *slog.Logger {
	if j.Log != nil {
		return j.Log
	}
	return slog.Default()
}

// RunOnce формирует и отправляет события на сегодня и чистит старый журнал. Повторный запуск в тот же день
// безопасен: дубликаты отсекает журнал доставки.
func (j *DailyJob) RunOnce(ctx context.Context) (DailyStats, error) {
	var st DailyStats
	now := j.Clock.Now().UTC()
	subs, err := j.Source.ListActiveWithDevices(ctx)
	if err != nil {
		return st, err
	}
	st.Subscriptions = len(subs)
	for _, s := range subs {
		for _, ev := range domain.DailyEvents(s, now) {
			st.Events++
			out, err := j.Dispatcher.Dispatch(ctx, ev)
			if err != nil {
				return st, err
			}
			if out == OutcomeSent {
				st.Sent++
			}
		}
	}
	if n, err := j.Deliveries.DeleteOlderThan(ctx, now.Add(-DeliveryRetention)); err != nil {
		j.log().Error("push: cannot purge old deliveries", "error", err)
	} else if n > 0 {
		j.log().Info("push: old deliveries purged", "count", n)
	}
	return st, nil
}

// maybeRun запускает задачу, если наступил её час и сегодня она ещё не отрабатывала успешно.
func (j *DailyJob) maybeRun(ctx context.Context) {
	now := j.Clock.Now().UTC()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	if now.Hour() < j.Hour || j.lastRun.Equal(today) {
		return
	}
	st, err := j.RunOnce(ctx)
	if err != nil {
		j.log().Error("push: daily job failed, will retry", "error", err)
		return // lastRun не обновляем: повтор на следующем тике
	}
	j.lastRun = today
	j.log().Info("push: daily job done", "subscriptions", st.Subscriptions, "events", st.Events, "sent", st.Sent)
}

// Run проверяет расписание сразу и затем каждые tick, пока ctx не отменён.
func (j *DailyJob) Run(ctx context.Context, tick time.Duration) {
	j.maybeRun(ctx)
	t := time.NewTicker(tick)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			j.maybeRun(ctx)
		}
	}
}
