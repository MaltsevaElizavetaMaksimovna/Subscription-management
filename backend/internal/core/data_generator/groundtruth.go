package datagenerator

import (
	"github.com/google/uuid"
)

// GroundTruthSchemaVersion увеличивается при несовместимых изменениях формата.
const GroundTruthSchemaVersion = 1

// Типы событий ground truth.
const (
	EventPriceChange   = "price_change"
	EventMissedPayment = "missed_payment"
	EventFailedCharge  = "failed_charge"
	EventRefund        = "refund"
)

// Исходы trial.
const (
	OutcomeConverted = "converted" // после trial началась платная подписка
	OutcomeCancelled = "cancelled" // платных списаний не было
	OutcomeActive    = "active"    // trial продолжается на конец dataset
	OutcomeNotTrial  = "not_a_trial"
)

// GroundTruth — «правильные ответы» для оценки детектора. Хранится отдельно от транзакций.
type GroundTruth struct {
	SchemaVersion int          `json:"schema_version"`
	Meta          TruthMeta    `json:"meta"`
	Entries       []TruthEntry `json:"entries"`
}

type TruthMeta struct {
	Seed             int64       `json:"seed"`
	StartDate        string      `json:"start_date"`
	EndDate          string      `json:"end_date"`
	Currency         string      `json:"currency"`
	UserIDs          []uuid.UUID `json:"user_ids"`
	TransactionCount int         `json:"transaction_count"`
	// SkippedScenarios — сценарии, которые не поместились в диапазон дат или не нашли мерчанта.
	SkippedScenarios []string `json:"skipped_scenarios,omitempty"`
}

// TruthEntry описывает один сценарий одного пользователя у одного (логического) мерчанта.
type TruthEntry struct {
	UserID      uuid.UUID    `json:"user_id"`
	CardID      uuid.UUID    `json:"card_id"` // карта, с которой проведены операции сценария
	Scenario    ScenarioKind `json:"scenario"`
	Description string       `json:"description"`
	// Merchant — каноническое имя; MerchantNames — все написания, реально попавшие в транзакции.
	Merchant       string            `json:"merchant"`
	MerchantNames  []string          `json:"merchant_names"`
	Category       string            `json:"category"`
	Subscription   SubscriptionTruth `json:"subscription"`
	Trial          *TrialTruth       `json:"trial,omitempty"`
	Events         []TruthEvent      `json:"events,omitempty"`
	TransactionIDs []uuid.UUID       `json:"transaction_ids"`
}

type SubscriptionTruth struct {
	Expected        bool   `json:"expected"`
	Cadence         string `json:"cadence,omitempty"` // weekly | monthly | yearly (как в БД)
	Amount          string `json:"amount,omitempty"`  // типичная (начальная) сумма
	FirstChargeDate string `json:"first_charge_date,omitempty"`
	LastChargeDate  string `json:"last_charge_date,omitempty"`
	Payments        int    `json:"payments,omitempty"`
}

type TrialTruth struct {
	Detected              bool       `json:"detected"`
	Outcome               string     `json:"outcome"`
	DurationDays          int        `json:"duration_days,omitempty"`
	ChargeAmount          string     `json:"charge_amount,omitempty"`
	Refunded              bool       `json:"refunded"`
	StartDate             string     `json:"start_date,omitempty"`
	ExpectedPaidStartDate string     `json:"expected_paid_start_date,omitempty"`
	Active                bool       `json:"active"`
	DaysToPaidStart       *int       `json:"days_to_paid_start_at_dataset_end,omitempty"`
	ChargeTransactionID   *uuid.UUID `json:"charge_transaction_id,omitempty"`
	RefundTransactionID   *uuid.UUID `json:"refund_transaction_id,omitempty"`
}

type TruthEvent struct {
	Type          string     `json:"type"`
	Date          string     `json:"date"`
	TransactionID *uuid.UUID `json:"transaction_id,omitempty"`
	// RelatedTransactionID: для refund — исходное списание, для failed_charge — повторная попытка.
	RelatedTransactionID *uuid.UUID `json:"related_transaction_id,omitempty"`
	FromAmount           string     `json:"from_amount,omitempty"`
	ToAmount             string     `json:"to_amount,omitempty"`
}
