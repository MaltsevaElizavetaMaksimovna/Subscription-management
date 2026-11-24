package fcm

import (
	"context"
	"log/slog"

	"subscriptions_analyze/internal/notifications/domain"
)

// LogSender пишет сообщения в лог вместо отправки: для разработки без Firebase. Токен маскируется.
type LogSender struct{ Log *slog.Logger }

var _ domain.Sender = LogSender{}

func (s LogSender) Send(_ context.Context, m domain.Message) error {
	log := s.Log
	if log == nil {
		log = slog.Default()
	}
	log.Info("push (FCM не настроен, сообщение не отправлено)",
		"token", maskToken(m.Token), "title", m.Title, "body", m.Body, "data", m.Data)
	return nil
}

func maskToken(t string) string {
	if len(t) <= 8 {
		return "***"
	}
	return t[:4] + "…" + t[len(t)-4:]
}
