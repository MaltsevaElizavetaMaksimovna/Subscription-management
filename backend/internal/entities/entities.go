// Package entities содержит доменные модели, соответствующие таблицам БД.
package entities

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

// ---- enums ---------------------------------------------------------------

type AuthType string

const (
	AuthTypeGuest AuthType = "guest"
	AuthTypeEmail AuthType = "email"
	AuthTypeOAuth AuthType = "oauth"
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

// ---- models --------------------------------------------------------------

// User - таблица users. Nullable-поля представлены указателями.
type User struct {
	ID               uuid.UUID  `json:"id"`
	AuthType         AuthType   `json:"auth_type"`
	Email            *string    `json:"email,omitempty"`
	PasswordHash     *string    `json:"-"`
	ExternalProvider *string    `json:"external_provider,omitempty"`
	ExternalID       *string    `json:"external_id,omitempty"`
	DisplayName      *string    `json:"display_name,omitempty"`
	AvatarURL        *string    `json:"avatar_url,omitempty"`
	AvatarUpdatedAt  *time.Time `json:"avatar_updated_at,omitempty"`
	CreatedAt        time.Time  `json:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"`
}

// Merchant - таблица merchants (получатель платежа).
type Merchant struct {
	ID        uuid.UUID `json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
}

// Transaction - таблица transactions.
type Transaction struct {
	ID              uuid.UUID       `json:"id"`
	UserID          uuid.UUID       `json:"user_id"`
	MerchantID      uuid.UUID       `json:"merchant_id"`
	MerchantName    string          `json:"merchant_name,omitempty"` // только чтение (JOIN)
	Amount          decimal.Decimal `json:"amount"`
	Currency        string          `json:"currency"`
	TransactionDate time.Time       `json:"transaction_date"`
	Category        *string         `json:"category,omitempty"`
	IsSynthetic     bool            `json:"is_synthetic"`
	CreatedAt       time.Time       `json:"created_at"`
}

// Subscription - таблица subscriptions.
type Subscription struct {
	ID               uuid.UUID          `json:"id"`
	UserID           uuid.UUID          `json:"user_id"`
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

// AmountHistory - таблица subscription_amount_history.
// TransactionID == nil для ручных правок.
type AmountHistory struct {
	ID             uuid.UUID       `json:"id"`
	SubscriptionID uuid.UUID       `json:"subscription_id"`
	TransactionID  *uuid.UUID      `json:"transaction_id,omitempty"`
	Amount         decimal.Decimal `json:"amount"`
	Currency       string          `json:"currency"`
	ChargedAt      time.Time       `json:"charged_at"`
	Source         AmountSource    `json:"source"`
	CreatedAt      time.Time       `json:"created_at"`
}

// AmountStats - агрегаты по истории сумм для расчёта CV (шаг 3 алгоритма).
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
