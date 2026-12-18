// Package domain модуля subscriptions: подписки, история сумм и порты доступа к данным.
package domain

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	txdomain "subscriptions_analyze/internal/transactions/domain"
)

var (
	ErrNotFound = errors.New("subscriptions: not found")
	ErrConflict = errors.New("subscriptions: conflict")
	// ErrInvalidTransition — действие (confirm/hide/reject/restore) недопустимо из текущего статуса.
	ErrInvalidTransition = errors.New("subscriptions: invalid state transition")
)

// State - решение пользователя по подписке. Хранится в БД (subscriptions.state).
type State string

const (
	// StateActive - подписка подтверждена и отслеживается.
	StateActive State = "active"
	// StateHidden - пользователь скрыл подписку.
	StateHidden State = "hidden"
	// StateRejected - пользователь отклонил найденную подписку («это не подписка»).
	StateRejected State = "rejected"
	// StatePending - подписка найдена детектором и ждёт решения пользователя.
	StatePending State = "pending"
)

func (s State) Valid() bool {
	switch s {
	case StateActive, StateHidden, StateRejected, StatePending:
		return true
	}
	return false
}

// Status — отображаемый статус подписки для мобильного клиента.
// В БД НЕ хранится: вычисляется на сервере (см. Subscription.DisplayStatus).
type Status string

const (
	// StatusPaid — текущий период оплачен, следующее списание не скоро.
	StatusPaid Status = "paid"
	// StatusUpcoming — предстоящая оплата (скоро следующее списание).
	StatusUpcoming Status = "upcoming"
	// StatusTrial — пробный период.
	StatusTrial Status = "trial"
	// StatusSkipped — ожидаемое списание не произошло (платёж пропущен).
	StatusSkipped Status = "skipped"
)

type Cadence string

const (
	CadenceWeekly  Cadence = "weekly"
	CadenceMonthly Cadence = "monthly"
	CadenceYearly  Cadence = "yearly"
)

func (c Cadence) Valid() bool {
	switch c {
	case CadenceWeekly, CadenceMonthly, CadenceYearly:
		return true
	}
	return false
}

type AmountSource string

const (
	SourceDetected  AmountSource = "detected"
	SourceManual    AmountSource = "manual"
	SourceCorrected AmountSource = "corrected"
)

// DefaultCurrency — валюта по умолчанию.
const DefaultCurrency = "RUB"

// Subscription — таблица subscriptions. CardID == nil, если карта не выбрана или основную карту
// определить не удалось; CardLast4 хранится отдельно и от наличия карты не зависит.
type Subscription struct {
	ID              uuid.UUID       `json:"id"`
	UserID          uuid.UUID       `json:"user_id"`
	CardID          *uuid.UUID      `json:"card_id,omitempty"`
	MerchantID      uuid.UUID       `json:"merchant_id"`
	MerchantName    string          `json:"merchant_name,omitempty"` // только чтение (JOIN)
	MerchantIcon    *string         `json:"merchant_icon,omitempty"` // только чтение (JOIN)
	State           State           `json:"state"`
	PreviousState   *State          `json:"previous_state,omitempty"` // только у hidden и rejected
	Title           *string         `json:"title,omitempty"`          // заданное пользователем; nil -> MerchantName
	IsManual        bool            `json:"is_manual"`                // добавлена пользователем вручную
	IsTrial         bool            `json:"is_trial"`
	ConfidenceScore decimal.Decimal `json:"confidence_score"`
	Cadence         Cadence         `json:"cadence"`

	TypicalAmount    decimal.Decimal  `json:"typical_amount"`
	PreviousAmount   *decimal.Decimal `json:"previous_amount,omitempty"`
	Currency         string           `json:"currency"`
	CardLast4        *string          `json:"card_last4,omitempty"`
	NextExpectedDate time.Time        `json:"next_expected_date"`
	FirstSeenDate    time.Time        `json:"first_seen_date"`
	LastSeenDate     time.Time        `json:"last_seen_date"`
	Explanation      string           `json:"explanation"`
	CreatedAt        time.Time        `json:"created_at"`
	UpdatedAt        time.Time        `json:"updated_at"`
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
	States        []State // пусто - любые; несколько - «state IN (...)»
	Cadence       *Cadence
	CardID        *uuid.UUID
	MinConfidence *decimal.Decimal
	Limit         int // 0 → 50
	Offset        int
}

// ManualMerge - данные ручного добавления, которыми обновляется уже существующая подписка.
// Всегда выставляет state = active (previous_state очищается), is_manual = true, confidence_score = 1.
// nil-поля не меняют текущее значение; даты расширяют диапазон просмотра (LEAST/GREATEST).
type ManualMerge struct {
	Title            *string
	TypicalAmount    decimal.Decimal
	PreviousAmount   *decimal.Decimal
	Currency         string
	NextExpectedDate time.Time
	CardID           *uuid.UUID
	CardLast4        *string
	IsTrial          bool
	Explanation      *string
	FirstSeenDate    time.Time
	LastSeenDate     time.Time
}

// SubscriptionUpdate — частичное обновление (nil — поле не меняется).
type SubscriptionUpdate struct {
	TypicalAmount    *decimal.Decimal
	PreviousAmount   *decimal.Decimal
	Title            *string
	Cadence          *Cadence
	NextExpectedDate *time.Time
	CardID           *uuid.UUID
	CardLast4        *string
	IsTrial          *bool
	Explanation      *string
}

// SubscriptionRepository — порт хранилища подписок. Все операции ограничены userID владельца.
type SubscriptionRepository interface {
	// Create вставляет подписку (ручное добавление). ErrConflict — подписка у этого
	// мерчанта с такой периодичностью уже есть.
	Create(ctx context.Context, s *Subscription) error
	// Upsert идемпотентен по (user_id, merchant_id, cadence). Решение пользователя (state)
	// существующей записи НЕ меняется — смотрите возвращённый State.
	Upsert(ctx context.Context, s *Subscription) error
	GetByID(ctx context.Context, userID, id uuid.UUID) (*Subscription, error)
	List(ctx context.Context, userID uuid.UUID, f SubscriptionFilter) ([]Subscription, error)
	Update(ctx context.Context, userID, id uuid.UUID, u SubscriptionUpdate) error
	// FindByNormalizedMerchant ищет подписку пользователя на получателя с таким нормализованным названием
	// (merchants.normalized_name) и периодичностью - ключ слияния ручных подписок. Нет - ErrNotFound.
	FindByNormalizedMerchant(ctx context.Context, userID uuid.UUID, normalizedName string, cadence Cadence) (*Subscription, error)
	// ApplyManual применяет к существующей подписке данные ручного добавления (см. ManualMerge).
	ApplyManual(ctx context.Context, userID, id uuid.UUID, m ManualMerge) error
	// UpdateState меняет state и previous_state, только если текущий state равен from (оптимистичная
	// проверка внутри транзакции). Если строка не найдена или state уже другой - ErrInvalidTransition.
	// Состояние меняется только этим методом: SubscriptionUpdate его не содержит.
	UpdateState(ctx context.Context, userID, id uuid.UUID, from, to State, previous *State) error
	Delete(ctx context.Context, userID, id uuid.UUID) error
	// ListActiveWithDevices - подтверждённые (active) подписки всех пользователей, у которых есть хотя бы один
	// активный FCM-токен: исходные данные ежедневной рассылки push. Порядок: по пользователю и дате списания.
	ListActiveWithDevices(ctx context.Context) ([]Subscription, error)
}

// AmountHistoryRepository — порт хранилища истории сумм.
type AmountHistoryRepository interface {
	// Upsert идемпотентен: по (subscription_id, transaction_id) либо, для ручных
	// записей без транзакции, по (subscription_id, charged_at).
	Upsert(ctx context.Context, h *AmountHistory) error
	// ListBySubscription — история одной подписки по возрастанию даты (без проверки владельца:
	// владение подписки проверяет вызывающий через SubscriptionRepository.GetByID).
	ListBySubscription(ctx context.Context, subscriptionID uuid.UUID) ([]AmountHistory, error)
	// ListBySubscriptionRange - то же с границами по charged_at (включительно); nil - граница не задана.
	ListBySubscriptionRange(ctx context.Context, subscriptionID uuid.UUID, from, to *time.Time) ([]AmountHistory, error)
	// GetManualOnDate возвращает запись без транзакции (manual/corrected) подписки на указанную дату
	// или ErrNotFound. На (subscription_id, charged_at) для таких записей действует уникальный индекс.
	GetManualOnDate(ctx context.Context, subscriptionID uuid.UUID, date time.Time) (*AmountHistory, error)
	// ListChargesByUser - совершённые списания активных (state = active) подписок пользователя за период
	// по charged_at (включительно), по возрастанию даты. В выборку входят записи истории, кроме corrected,
	// у которых нет транзакции (ручная запись) либо транзакция COMPLETED и DEBIT.
	ListChargesByUser(ctx context.Context, userID uuid.UUID, from, to time.Time) ([]AmountHistory, error)
	// ListByUser — истории всех подписок пользователя одним запросом.
	ListByUser(ctx context.Context, userID uuid.UUID) ([]AmountHistory, error)
	GetLast(ctx context.Context, subscriptionID uuid.UUID) (*AmountHistory, error)
	Stats(ctx context.Context, subscriptionID uuid.UUID) (AmountStats, error)
	// GetAllTransactionsBySubscription — операции, из которых сложена история подписки
	// (по subscription_amount_history.transaction_id), от новых к старым.
	// Подписка должна принадлежать userID, иначе вернётся пустой список.
	GetAllTransactionsBySubscription(ctx context.Context, userID, subscriptionID uuid.UUID) ([]txdomain.Transaction, error)
}
