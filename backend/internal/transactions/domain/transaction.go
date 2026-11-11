package domain

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

var (
	ErrNotFound = errors.New("transactions: not found")
	ErrConflict = errors.New("transactions: conflict")
)

// направление операции. всегда положительный
type TransactionType string

const (
	TransactionTypeDebit  TransactionType = "DEBIT"  // списание
	TransactionTypeCredit TransactionType = "CREDIT" // зачисление
)

// Итог операции. Детектор должен учитывать только завершенные
type TransactionStatus string

const (
	TransactionStatusCompleted TransactionStatus = "COMPLETED"
	TransactionStatusFailed    TransactionStatus = "FAILED"
)

// Таблица merchants (получатель платежа)
type Merchant struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
	// NormalizedName — Name в виде для сравнения (см. NormalizeMerchantName); заполняется репозиторием.
	NormalizedName string    `json:"normalized_name"`
	IconURL        *string   `json:"icon_url,omitempty"`
	CreatedAt      time.Time `json:"created_at"`
}

// Таблица transactions, cardID обязателен
type Transaction struct {
	ID              uuid.UUID         `json:"id"`
	UserID          uuid.UUID         `json:"user_id"`
	CardID          uuid.UUID         `json:"card_id"`
	MerchantID      uuid.UUID         `json:"merchant_id"`
	MerchantName    string            `json:"merchant_name,omitempty"` // только чтение (JOIN)
	Amount          decimal.Decimal   `json:"amount"`
	Currency        string            `json:"currency"`
	TransactionDate time.Time         `json:"transaction_date"`
	Type            TransactionType   `json:"transaction_type"`
	Status          TransactionStatus `json:"status"`
	Category        *string           `json:"category,omitempty"`
	IsSynthetic     bool              `json:"is_synthetic"`
	CreatedAt       time.Time         `json:"created_at"`
}

// Фильтры списка операций пользователя.
type TransactionFilter struct {
	CardID *uuid.UUID
	From   *time.Time // включительно
	To     *time.Time // включительно
	Limit  int        // 0 - 50, максимум 200
	Offset int
}

// Порт хранилища получателей платежей
type MerchantRepository interface {
	// GetOrCreateByName идемпотентно возвращает мерчанта по имени
	GetOrCreateByName(ctx context.Context, name string) (*Merchant, error)
	GetByID(ctx context.Context, id uuid.UUID) (*Merchant, error)
}

// Порт хранилища операций.
type TransactionRepository interface {
	// Вставляет операции одним батчем (ID генерируется, если пуст).
	CreateBatch(ctx context.Context, txs []Transaction) error
	// Возвращает операции, отсортированные по (merchant, date) - удобно для группировки.
	ListByUser(ctx context.Context, userID uuid.UUID) ([]Transaction, error)
	// List - операции пользователя по убыванию даты (с фильтрами и пагинацией).
	List(ctx context.Context, userID uuid.UUID, f TransactionFilter) ([]Transaction, error)
	// Delete удаляет операцию пользователя. ErrNotFound - не найдена или чужая.
	Delete(ctx context.Context, userID, id uuid.UUID) error
	// MerchantNamesByUser - различные названия получателей в операциях пользователя.
	MerchantNamesByUser(ctx context.Context, userID uuid.UUID) ([]string, error)
	CountByUser(ctx context.Context, userID uuid.UUID) (int64, error)
	DeleteSyntheticByUser(ctx context.Context, userID uuid.UUID) (int64, error)
}
