package usecase

import (
	"context"
	"regexp"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	carddomain "subscriptions_analyze/internal/cards/domain"
	"subscriptions_analyze/internal/platform/clock"
	"subscriptions_analyze/internal/platform/validation"
	"subscriptions_analyze/internal/transactions/domain"
)

const (
	maxMerchantNameRunes = 255
	maxCategoryRunes     = 50
)

var maxAmount = decimal.RequireFromString("9999999999.99")

var currencyRe = regexp.MustCompile(`^[A-Z]{3}$`)

// TxRunner выполняет fn в одной транзакции БД
type TxRunner interface {
	WithTx(ctx context.Context, fn func(ctx context.Context) error) error
}

type Service struct {
	Tx           TxRunner
	Transactions domain.TransactionRepository
	Merchants    domain.MerchantRepository
	Cards        carddomain.CardRepository
	Clock        clock.Clock
}

// List возвращает операции пользователя (новые сначала).
func (s *Service) List(ctx context.Context, userID uuid.UUID, f domain.TransactionFilter) ([]domain.Transaction, error) {
	if f.From != nil && f.To != nil && f.From.After(*f.To) {
		return nil, validation.New("from", "дата начала позже даты окончания")
	}
	return s.Transactions.List(ctx, userID, f)
}

// Delete удаляет операцию пользователя.
func (s *Service) Delete(ctx context.Context, userID, id uuid.UUID) error {
	return s.Transactions.Delete(ctx, userID, id)
}
