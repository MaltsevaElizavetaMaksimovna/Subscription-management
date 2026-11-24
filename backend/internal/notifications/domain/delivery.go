package domain

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
)

// ChannelID - канал уведомлений Android, заданный в клиентском приложении.
const ChannelID = "subscription_updates"

// Event - уведомление, которое нужно отправить пользователю.
type Event struct {
	UserID         uuid.UUID
	SubscriptionID *uuid.UUID // nil, если уведомление не связано с конкретной подпиской
	Type           Type
	// DedupKey - ключ идемпотентности события: «тип:подписка:дата». Одно и то же событие, обработанное
	// повторно (повторный поиск, перезапуск задачи, два экземпляра сервиса), отправляется один раз.
	DedupKey string
	Title    string
	Body     string
}

// Message - сообщение для одного FCM-токена. Data содержит только строки (требование FCM) и не несёт
// секретных или избыточных данных: type и, если есть, subscription_id.
type Message struct {
	Token string
	Title string
	Body  string
	Data  map[string]string
}

// NewMessage собирает сообщение для токена из события.
func NewMessage(token string, ev Event) Message {
	data := map[string]string{"type": string(ev.Type)}
	if ev.SubscriptionID != nil {
		data["subscription_id"] = ev.SubscriptionID.String()
	}
	return Message{Token: token, Title: ev.Title, Body: ev.Body, Data: data}
}

// Sender отправляет сообщение на один FCM-токен. Ошибки классифицирует так:
//   - errors.Is(err, ErrInvalidToken): FCM явно сообщил, что токен недействителен - токен деактивируется;
//   - errors.As(err, *TransientError): временная ошибка (квота, недоступность) - можно повторить;
//   - прочие: постоянная ошибка (настройки, формат сообщения) - повторять бессмысленно.
type Sender interface {
	Send(ctx context.Context, msg Message) error
}

// ErrInvalidToken - FCM сообщил, что токен недействителен или не зарегистрирован.
var ErrInvalidToken = errors.New("push: invalid device token")

// TransientError - временная ошибка доставки.
type TransientError struct {
	Err        error
	RetryAfter time.Duration // 0 - не указано
}

func (e *TransientError) Error() string { return "push: transient error: " + e.Err.Error() }
func (e *TransientError) Unwrap() error { return e.Err }

// DeliveryStatus - состояние записи журнала доставки.
type DeliveryStatus string

const (
	DeliveryPending DeliveryStatus = "pending"
	DeliverySent    DeliveryStatus = "sent"
	// DeliverySkipped: отправлять некуда (у пользователя не осталось действительных токенов).
	DeliverySkipped DeliveryStatus = "skipped"
	// DeliveryFailed: все попытки отправки завершились ошибкой; событие можно обработать повторно.
	DeliveryFailed DeliveryStatus = "failed"
)

// NewDelivery - заявка на отправку события (запись журнала notification_deliveries).
type NewDelivery struct {
	UserID         uuid.UUID
	SubscriptionID *uuid.UUID
	Type           Type
	DedupKey       string
	At             time.Time
	// MaxAttempts - сколько раз событие можно брать в обработку: упавшую (failed) доставку повторная
	// обработка берёт снова, пока число попыток меньше этого значения.
	MaxAttempts int
}

// DeliveryRepository - журнал доставки: гарантия «одно событие - одна отправка». Это не история уведомлений
// для пользователя (API списка нет).
type DeliveryRepository interface {
	// Claim атомарно берёт событие в обработку: вставляет запись pending (attempts = 1) либо, если такая
	// запись уже есть в состоянии failed и попыток меньше MaxAttempts, возвращает её в pending
	// (attempts + 1). claimed=false - событие уже обработано, обрабатывается или исчерпало попытки.
	Claim(ctx context.Context, d NewDelivery) (id uuid.UUID, claimed bool, err error)
	// Finish фиксирует итог обработки: sent, skipped или failed.
	Finish(ctx context.Context, id uuid.UUID, status DeliveryStatus, at time.Time) error
	// DeleteOlderThan удаляет записи журнала старше before (хранение ограничено).
	DeleteOlderThan(ctx context.Context, before time.Time) (int64, error)
}
