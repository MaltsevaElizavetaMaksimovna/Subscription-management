// Package domain модуля subscriptions: подписки, история сумм и порты доступа к данным.
package domain

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

var (
	ErrNotFound = errors.New("subscriptions: not found")
	ErrConflict = errors.New("subscriptions: conflict")
)

type SubscriptionStatus string

const (
	StatusActive   SubscriptionStatus = "active"
	StatusHidden   SubscriptionStatus = "hidden"
	StatusRejected SubscriptionStatus = "rejected"
	StatusPending  SubscriptionStatus = "pending"
)

type Cadence string

const (
	CadenceWeekly  Cadence = "weekly"
	CadenceMonthly Cadence = "monthly"
	CadenceYearly  Cadence = "yearly"
)

type AmountSource string

const (
	SourceDetected  AmountSource = "detected"
	SourceManual    AmountSource = "manual"
	SourceCorrected AmountSource = "corrected"
)

// Subscription — таблица subscriptions. CardID == nil, если основную карту
// определить однозначно не удалось (подписка списывается с нескольких карт).
type Subscription struct {
	ID               uuid.UUID          `json:"id"`
	UserID           uuid.UUID          `json:"user_id"`
	CardID           *uuid.UUID         `json:"card_id,omitempty"`
	MerchantID       uuid.UUID          `json:"merchant_id"`
	MerchantName     string             `json:"merchant_name,omitempty"` // только чтение (JOIN)
	Status           SubscriptionStatus `json:"status"`
	ConfidenceScore  decimal.Decimal    `json:"confidence_score"`
	Cadence          Cadence            `json:"cadence"`
	TypicalAmount    decimal.Decimal    `json:"typical_amount"`
	NextExpectedDate time.Time          `json:"next_expected_date"`
	FirstSeenDate    time.Time          `json:"first_seen_date"`
	LastSeenDate     time.Time          `json:"last_seen_date"`
	Explanation      json.RawMessage    `json:"explanation"`
	CreatedAt        time.Time          `json:"created_at"`
	UpdatedAt        time.Time          `json:"updated_at"`
}

// AmountHistory — таблица subscription_amount_history.
// TransactionID == nil для ручных правок; CardID — карта конкретного списания.
type AmountHistory struct {
	ID             uuid.UUID       `json:"id"`
	SubscriptionID uuid.UUID       `json:"subscription_id"`
	TransactionID  *uuid.UUID      `json:"transaction_id,omitempty"`
	CardID         *uuid.UUID      `json:"card_id,omitempty"`
	Amount         decimal.Decimal `json:"amount"`
	Currency       string          `json:"currency"`
	ChargedAt      time.Time       `json:"charged_at"`
	Source         AmountSource    `json:"source"`
	CreatedAt      time.Time       `json:"created_at"`
}

// AmountStats — агрегаты по истории сумм для расчёта CV (шаг 3 алгоритма).
type AmountStats struct {
	Count  int
	Mean   decimal.Decimal
	StdDev decimal.Decimal
}

// CV возвращает коэффициент вариации σ/μ (0, если среднее равно нулю).
func (s AmountStats) CV() decimal.Decimal {
	if s.Mean.IsZero() {
		return decimal.Zero
	}
	return s.StdDev.Div(s.Mean.Abs())
}

type SubscriptionFilter struct {
	Status        *SubscriptionStatus
	Cadence       *Cadence
	CardID        *uuid.UUID
	MinConfidence *decimal.Decimal
	Limit         int // 0 → 50
	Offset        int
}

type SubscriptionUpdate struct {
	TypicalAmount    *decimal.Decimal
	NextExpectedDate *time.Time
	Status           *SubscriptionStatus
	CardID           *uuid.UUID
}

// SubscriptionRepository — порт хранилища подписок.
type SubscriptionRepository interface {
	// Upsert идемпотентен по (user_id, merchant_id, cadence). Статус существующей
	// записи НЕ меняется (rejected/hidden сохраняются) — смотрите возвращённый Status.
	Upsert(ctx context.Context, s *Subscription) error
	GetByID(ctx context.Context, userID, id uuid.UUID) (*Subscription, error)
	List(ctx context.Context, userID uuid.UUID, f SubscriptionFilter) ([]Subscription, error)
	Update(ctx context.Context, userID, id uuid.UUID, u SubscriptionUpdate) error
	Delete(ctx context.Context, userID, id uuid.UUID) error
}

// AmountHistoryRepository — порт хранилища истории сумм.
type AmountHistoryRepository interface {
	// Upsert идемпотентен: по (subscription_id, transaction_id) либо, для ручных
	// записей без транзакции, по (subscription_id, charged_at).
	Upsert(ctx context.Context, h *AmountHistory) error
	ListBySubscription(ctx context.Context, subscriptionID uuid.UUID) ([]AmountHistory, error)
	GetLast(ctx context.Context, subscriptionID uuid.UUID) (*AmountHistory, error)
	Stats(ctx context.Context, subscriptionID uuid.UUID) (AmountStats, error)
}
