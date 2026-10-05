// Package repository содержит интерфейсы и PostgreSQL-реализации доступа к данным.
package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/shopspring/decimal"

	"subscriptions_analyze/internal/entities"
)

var (
	ErrNotFound = errors.New("repository: not found")
	ErrConflict = errors.New("repository: conflict")
)

// DBTX - общий интерфейс для *pgxpool.Pool и pgx.Tx, чтобы репозитории
// работали и вне транзакции, и внутри неё.
type DBTX interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
	SendBatch(ctx context.Context, b *pgx.Batch) pgx.BatchResults
}

// ---- интерфейсы ----------------------------------------------------------

type UserRepository interface {
	Create(ctx context.Context, u *entities.User) error
	GetByID(ctx context.Context, id uuid.UUID) (*entities.User, error)
	GetByEmail(ctx context.Context, email string) (*entities.User, error)
	GetByExternal(ctx context.Context, provider, externalID string) (*entities.User, error)
	UpdateDisplayName(ctx context.Context, id uuid.UUID, name *string) error
	UpdateAvatar(ctx context.Context, id uuid.UUID, avatarURL *string) error
	Delete(ctx context.Context, id uuid.UUID) error
}

type MerchantRepository interface {
	// GetOrCreateByName идемпотентно возвращает мерчанта по имени.
	GetOrCreateByName(ctx context.Context, name string) (*entities.Merchant, error)
	GetByID(ctx context.Context, id uuid.UUID) (*entities.Merchant, error)
}

type TransactionRepository interface {
	// CreateBatch вставляет операции одним батчем (ID генерируется, если пуст).
	CreateBatch(ctx context.Context, txs []entities.Transaction) error
	// ListByUser возвращает операции, отсортированные по (merchant, date) - удобно для группировки.
	ListByUser(ctx context.Context, userID uuid.UUID) ([]entities.Transaction, error)
	DeleteSyntheticByUser(ctx context.Context, userID uuid.UUID) (int64, error)
}

type SubscriptionFilter struct {
	Status        *entities.SubscriptionStatus
	Cadence       *entities.Cadence
	MinConfidence *decimal.Decimal
	Limit         int // 0 → 50
	Offset        int
}

type SubscriptionUpdate struct {
	TypicalAmount    *decimal.Decimal
	NextExpectedDate *time.Time
	Status           *entities.SubscriptionStatus
}

type SubscriptionRepository interface {
	// Upsert идемпотентен по (user_id, merchant_id, cadence). Статус существующей
	// записи НЕ меняется (rejected/hidden сохраняются) - смотрите возвращённый Status.
	Upsert(ctx context.Context, s *entities.Subscription) error
	GetByID(ctx context.Context, userID, id uuid.UUID) (*entities.Subscription, error)
	List(ctx context.Context, userID uuid.UUID, f SubscriptionFilter) ([]entities.Subscription, error)
	Update(ctx context.Context, userID, id uuid.UUID, u SubscriptionUpdate) error
	Delete(ctx context.Context, userID, id uuid.UUID) error
}

type AmountHistoryRepository interface {
	// Upsert идемпотентен: по (subscription_id, transaction_id) либо, для ручных
	// записей без транзакции, по (subscription_id, charged_at).
	Upsert(ctx context.Context, h *entities.AmountHistory) error
	ListBySubscription(ctx context.Context, subscriptionID uuid.UUID) ([]entities.AmountHistory, error)
	GetLast(ctx context.Context, subscriptionID uuid.UUID) (*entities.AmountHistory, error)
	Stats(ctx context.Context, subscriptionID uuid.UUID) (entities.AmountStats, error)
}

// ---- агрегатор и транзакции ----------------------------------------------

type Repositories struct {
	Users         UserRepository
	Merchants     MerchantRepository
	Transactions  TransactionRepository
	Subscriptions SubscriptionRepository
	AmountHistory AmountHistoryRepository
}

func New(db DBTX) *Repositories {
	return &Repositories{
		Users:         &userRepo{db},
		Merchants:     &merchantRepo{db},
		Transactions:  &transactionRepo{db},
		Subscriptions: &subscriptionRepo{db},
		AmountHistory: &amountHistoryRepo{db},
	}
}

// TxManager запускает функцию в одной транзакции (нужно, например, для пересчёта подписок).
type TxManager struct{ pool *pgxpool.Pool }

func NewTxManager(pool *pgxpool.Pool) *TxManager { return &TxManager{pool: pool} }

func (m *TxManager) WithTx(ctx context.Context, fn func(r *Repositories) error) error {
	tx, err := m.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }() // no-op после Commit

	if err := fn(New(tx)); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit tx: %w", err)
	}
	return nil
}

// mapErr переводит ошибки pgx в доменные.
func mapErr(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" { // unique_violation
		return ErrConflict
	}
	return err
}
