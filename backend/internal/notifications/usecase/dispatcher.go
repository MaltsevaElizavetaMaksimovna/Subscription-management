package usecase

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"subscriptions_analyze/internal/notifications/domain"
	"subscriptions_analyze/internal/platform/clock"
)

// Outcome - итог обработки события.
type Outcome string

const (
	OutcomeSent       Outcome = "sent"       // доставлено хотя бы на один токен
	OutcomeDisabled   Outcome = "disabled"   // тип выключен в настройках пользователя
	OutcomeNoDevices  Outcome = "no_devices" // нет активных токенов
	OutcomeDuplicate  Outcome = "duplicate"  // событие уже отправлено/обрабатывается/исчерпало попытки
	OutcomeNoValidTok Outcome = "no_valid"   // все токены оказались недействительными (деактивированы)
	OutcomeFailed     Outcome = "failed"     // не удалось отправить (временные или постоянные ошибки)
	OutcomeInvalid    Outcome = "invalid"    // неподдерживаемый тип события
)

// DispatchConfig - параметры отправки.
type DispatchConfig struct {
	// MaxAttempts - сколько раз событие можно брать в обработку (первая отправка + повторные обработки failed).
	MaxAttempts int
	// SendAttempts - сколько раз подряд пробовать один токен при временных ошибках.
	SendAttempts int
	// Backoff - пауза перед второй попыткой, дальше удваивается; Retry-After от FCM учитывается (до MaxBackoff).
	Backoff    time.Duration
	MaxBackoff time.Duration
}

// DefaultDispatchConfig - 3 обработки события, 3 попытки на токен, паузы 1 с, 2 с, ... до 30 с.
func DefaultDispatchConfig() DispatchConfig {
	return DispatchConfig{MaxAttempts: 3, SendAttempts: 3, Backoff: time.Second, MaxBackoff: 30 * time.Second}
}

// Dispatcher отправляет события пользователю: проверяет настройки, дедуплицирует по журналу доставки,
// шлёт на все активные токены, деактивирует недействительные и повторяет временные ошибки с ограничением.
type Dispatcher struct {
	Deliveries domain.DeliveryRepository
	Tokens     domain.DeviceTokenRepository
	Settings   domain.SettingsRepository
	Sender     domain.Sender
	Clock      clock.Clock
	Log        *slog.Logger
	Config     DispatchConfig
	// Sleep - ожидание между повторами; nil - настоящая пауза. Переопределяется в тестах.
	Sleep func(ctx context.Context, d time.Duration) error
}

func (d *Dispatcher) cfg() DispatchConfig {
	c, def := d.Config, DefaultDispatchConfig()
	if c.MaxAttempts <= 0 {
		c.MaxAttempts = def.MaxAttempts
	}
	if c.SendAttempts <= 0 {
		c.SendAttempts = def.SendAttempts
	}
	if c.Backoff <= 0 {
		c.Backoff = def.Backoff
	}
	if c.MaxBackoff <= 0 {
		c.MaxBackoff = def.MaxBackoff
	}
	return c
}

func (d *Dispatcher) log() *slog.Logger {
	if d.Log != nil {
		return d.Log
	}
	return slog.Default()
}

func (d *Dispatcher) sleep(ctx context.Context, dur time.Duration) error {
	if d.Sleep != nil {
		return d.Sleep(ctx, dur)
	}
	t := time.NewTimer(dur)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}

// Notify обрабатывает событие и логирует итог; ошибка возвращается только при сбое хранилища.
// Удобная обёртка для вызывающих, которым итог не нужен (детектор, ежедневная задача).
func (d *Dispatcher) Notify(ctx context.Context, ev domain.Event) error {
	out, err := d.Dispatch(ctx, ev)
	if err != nil {
		return err
	}
	d.log().Debug("push dispatched", "type", ev.Type, "user_id", ev.UserID, "key", ev.DedupKey, "outcome", out)
	return nil
}

// Dispatch обрабатывает событие и возвращает итог.
//
//  1. тип выключен в настройках пользователя - ничего не отправляется и не записывается;
//  2. нет активных токенов - то же;
//  3. событие берётся в журнал (Claim): повторная обработка того же ключа не отправит push второй раз;
//  4. отправка на каждый токен: недействительный токен деактивируется, временная ошибка повторяется;
//  5. итог пишется в журнал: sent / skipped / failed.
func (d *Dispatcher) Dispatch(ctx context.Context, ev domain.Event) (Outcome, error) {
	if !ev.Type.Valid() || ev.DedupKey == "" {
		return OutcomeInvalid, nil
	}
	settings, err := d.Settings.Get(ctx, ev.UserID)
	if err != nil {
		return "", fmt.Errorf("settings: %w", err)
	}
	if !settings.Enabled(ev.Type) {
		return OutcomeDisabled, nil
	}
	tokens, err := d.Tokens.ListActive(ctx, ev.UserID)
	if err != nil {
		return "", fmt.Errorf("tokens: %w", err)
	}
	if len(tokens) == 0 {
		return OutcomeNoDevices, nil
	}

	cfg := d.cfg()
	now := d.Clock.Now().UTC()
	id, claimed, err := d.Deliveries.Claim(ctx, domain.NewDelivery{
		UserID: ev.UserID, SubscriptionID: ev.SubscriptionID, Type: ev.Type, DedupKey: ev.DedupKey,
		At: now, MaxAttempts: cfg.MaxAttempts,
	})
	if err != nil {
		return "", fmt.Errorf("claim: %w", err)
	}
	if !claimed {
		return OutcomeDuplicate, nil
	}

	delivered, invalid, failed := 0, 0, 0
	for _, t := range tokens {
		switch err := d.sendWithRetry(ctx, domain.NewMessage(t.Token, ev), cfg); {
		case err == nil:
			delivered++
		case errors.Is(err, domain.ErrInvalidToken):
			invalid++
			if derr := d.Tokens.Deactivate(ctx, t.Token); derr != nil {
				d.log().Error("push: cannot deactivate token", "user_id", ev.UserID, "error", derr)
			}
		default:
			failed++
			d.log().Warn("push: send failed", "type", ev.Type, "user_id", ev.UserID, "error", err)
		}
	}

	status, out := domain.DeliverySent, OutcomeSent
	switch {
	case delivered > 0:
	case failed > 0:
		status, out = domain.DeliveryFailed, OutcomeFailed
	default: // все токены недействительны
		status, out = domain.DeliverySkipped, OutcomeNoValidTok
	}
	// запись итога не должна теряться из-за отмены ctx (остановка сервера)
	fctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	if err := d.Deliveries.Finish(fctx, id, status, d.Clock.Now().UTC()); err != nil {
		return out, fmt.Errorf("finish delivery: %w", err)
	}
	return out, nil
}

// sendWithRetry отправляет на один токен; временные ошибки повторяются до SendAttempts раз с растущей паузой.
func (d *Dispatcher) sendWithRetry(ctx context.Context, m domain.Message, cfg DispatchConfig) error {
	pause := cfg.Backoff
	var err error
	for attempt := 1; ; attempt++ {
		if err = d.Sender.Send(ctx, m); err == nil {
			return nil
		}
		var te *domain.TransientError
		if !errors.As(err, &te) || attempt >= cfg.SendAttempts {
			return err
		}
		wait := pause
		if te.RetryAfter > wait {
			wait = te.RetryAfter
		}
		if wait > cfg.MaxBackoff {
			wait = cfg.MaxBackoff
		}
		if serr := d.sleep(ctx, wait); serr != nil {
			return serr
		}
		pause *= 2
	}
}
