package repository

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"subscriptions_analyze/internal/platform/database"
	"subscriptions_analyze/internal/subscriptions/domain"
	txdomain "subscriptions_analyze/internal/transactions/domain"
)

type amountHistoryRepo struct{ db database.Executor }

// NewAmountHistoryRepository создаёт репозиторий истории сумм подписок.
func NewAmountHistoryRepository(db database.Executor) domain.AmountHistoryRepository {
	return &amountHistoryRepo{db: db}
}

const ahCols = `id, subscription_id, transaction_id, card_id, amount, currency, charged_at, source, created_at`

func scanHistory(r rowScanner) (*domain.AmountHistory, error) {
	var h domain.AmountHistory
	if err := r.Scan(&h.ID, &h.SubscriptionID, &h.TransactionID, &h.CardID, &h.Amount, &h.Currency,
		&h.ChargedAt, &h.Source, &h.CreatedAt); err != nil {
		return nil, mapErr(err)
	}
	return &h, nil
}

func (r *amountHistoryRepo) Upsert(ctx context.Context, h *domain.AmountHistory) error {
	if h.ID == uuid.Nil {
		h.ID = uuid.New()
	}
	if h.Currency == "" {
		h.Currency = domain.DefaultCurrency
	}
	if h.Source == "" {
		h.Source = domain.SourceDetected
	}

	// Разные conflict target для записей с транзакцией и ручных (без неё).
	conflict := `ON CONFLICT (subscription_id, transaction_id)`
	if h.TransactionID == nil {
		conflict = `ON CONFLICT (subscription_id, charged_at) WHERE transaction_id IS NULL`
	}

	err := r.db.DB(ctx).QueryRow(ctx, `
		INSERT INTO subscription_amount_history
			(id, subscription_id, transaction_id, card_id, amount, currency, charged_at, source)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8) `+conflict+` DO UPDATE SET
			card_id    = EXCLUDED.card_id,
			amount     = EXCLUDED.amount,
			charged_at = EXCLUDED.charged_at,
			source     = EXCLUDED.source
		RETURNING id, created_at`,
		h.ID, h.SubscriptionID, h.TransactionID, h.CardID, h.Amount, h.Currency, h.ChargedAt, h.Source,
	).Scan(&h.ID, &h.CreatedAt)
	return mapErr(err)
}

func collectHistory(rows interface {
	Next() bool
	Err() error
	Scan(dest ...any) error
}) ([]domain.AmountHistory, error) {
	out := []domain.AmountHistory{}
	for rows.Next() {
		h, err := scanHistory(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *h)
	}
	return out, rows.Err()
}

func (r *amountHistoryRepo) ListBySubscription(ctx context.Context, subscriptionID uuid.UUID) ([]domain.AmountHistory, error) {
	rows, err := r.db.DB(ctx).Query(ctx,
		`SELECT `+ahCols+` FROM subscription_amount_history
		 WHERE subscription_id = $1 ORDER BY charged_at, created_at, id`, subscriptionID)
	if err != nil {
		return nil, mapErr(err)
	}
	defer rows.Close()
	return collectHistory(rows)
}

func (r *amountHistoryRepo) ListBySubscriptionRange(ctx context.Context, subscriptionID uuid.UUID, from, to *time.Time) ([]domain.AmountHistory, error) {
	rows, err := r.db.DB(ctx).Query(ctx,
		`SELECT `+ahCols+` FROM subscription_amount_history
		 WHERE subscription_id = $1
		   AND ($2::date IS NULL OR charged_at >= $2::date)
		   AND ($3::date IS NULL OR charged_at <= $3::date)
		 ORDER BY charged_at, created_at, id`, subscriptionID, from, to)
	if err != nil {
		return nil, mapErr(err)
	}
	defer rows.Close()
	return collectHistory(rows)
}

func (r *amountHistoryRepo) ListChargesByUser(ctx context.Context, userID uuid.UUID, from, to time.Time) ([]domain.AmountHistory, error) {
	rows, err := r.db.DB(ctx).Query(ctx, `
		SELECT h.id, h.subscription_id, h.transaction_id, h.card_id, h.amount, h.currency, h.charged_at, h.source, h.created_at
		FROM subscription_amount_history h
		JOIN subscriptions s ON s.id = h.subscription_id
		WHERE s.user_id = $1 AND s.state = 'active'
		  AND h.charged_at BETWEEN $2::date AND $3::date
		  AND h.source <> 'corrected'
		  AND (h.transaction_id IS NULL OR EXISTS (
		        SELECT 1 FROM transactions t
		        WHERE t.id = h.transaction_id AND t.status = 'COMPLETED' AND t.transaction_type = 'DEBIT'))
		ORDER BY h.charged_at, h.created_at, h.id`, userID, from, to)
	if err != nil {
		return nil, mapErr(err)
	}
	defer rows.Close()
	return collectHistory(rows)
}

func (r *amountHistoryRepo) GetManualOnDate(ctx context.Context, subscriptionID uuid.UUID, date time.Time) (*domain.AmountHistory, error) {
	return scanHistory(r.db.DB(ctx).QueryRow(ctx,
		`SELECT `+ahCols+` FROM subscription_amount_history
		 WHERE subscription_id = $1 AND charged_at = $2::date AND transaction_id IS NULL`, subscriptionID, date))
}

func (r *amountHistoryRepo) ListByUser(ctx context.Context, userID uuid.UUID) ([]domain.AmountHistory, error) {
	rows, err := r.db.DB(ctx).Query(ctx, `
		SELECT h.id, h.subscription_id, h.transaction_id, h.card_id, h.amount, h.currency,
		       h.charged_at, h.source, h.created_at
		FROM subscription_amount_history h
		JOIN subscriptions s ON s.id = h.subscription_id
		WHERE s.user_id = $1
		ORDER BY h.subscription_id, h.charged_at, h.created_at, h.id`, userID)
	if err != nil {
		return nil, mapErr(err)
	}
	defer rows.Close()
	return collectHistory(rows)
}

func (r *amountHistoryRepo) GetLast(ctx context.Context, subscriptionID uuid.UUID) (*domain.AmountHistory, error) {
	return scanHistory(r.db.DB(ctx).QueryRow(ctx,
		`SELECT `+ahCols+` FROM subscription_amount_history
		 WHERE subscription_id = $1 ORDER BY charged_at DESC, created_at DESC LIMIT 1`, subscriptionID))
}

// Stats считает count / avg / σ (генеральное СКО) прямо в БД — без парсинга JSONB.
func (r *amountHistoryRepo) Stats(ctx context.Context, subscriptionID uuid.UUID) (domain.AmountStats, error) {
	var st domain.AmountStats
	var mean, std decimal.NullDecimal
	err := r.db.DB(ctx).QueryRow(ctx, `
		SELECT COUNT(*), AVG(amount), STDDEV_POP(amount)
		FROM subscription_amount_history WHERE subscription_id = $1`, subscriptionID,
	).Scan(&st.Count, &mean, &std)
	if err != nil {
		return st, mapErr(err)
	}
	st.Mean, st.StdDev = mean.Decimal, std.Decimal // NULL → 0
	return st, nil
}

// GetAllTransactionsBySubscription возвращает операции подписки: те операции пользователя,
// на которые ссылается история сумм этой подписки (subscription_amount_history.transaction_id).
// Владелец проверяется прямо в запросе (s.user_id), чужая подписка даёт пустой список.
func (r *amountHistoryRepo) GetAllTransactionsBySubscription(
	ctx context.Context, userID, subscriptionID uuid.UUID) ([]txdomain.Transaction, error) {

	rows, err := r.db.DB(ctx).Query(ctx, `
		SELECT t.id, t.user_id, t.card_id, t.merchant_id, m.name, t.amount, t.currency,
		       t.transaction_date, t.category, t.is_synthetic, t.created_at,
		       t.transaction_type, t.status
		FROM subscription_amount_history h
		JOIN subscriptions s ON s.id = h.subscription_id
		JOIN transactions  t ON t.id = h.transaction_id AND t.user_id = s.user_id
		JOIN merchants     m ON m.id = t.merchant_id
		WHERE h.subscription_id = $1 AND s.user_id = $2
		ORDER BY t.transaction_date DESC, t.created_at DESC, t.id`, subscriptionID, userID)
	if err != nil {
		return nil, mapErr(err)
	}
	defer rows.Close()

	out := []txdomain.Transaction{}
	for rows.Next() {
		var t txdomain.Transaction
		if err := rows.Scan(&t.ID, &t.UserID, &t.CardID, &t.MerchantID, &t.MerchantName, &t.Amount,
			&t.Currency, &t.TransactionDate, &t.Category, &t.IsSynthetic, &t.CreatedAt,
			&t.Type, &t.Status); err != nil {
			return nil, mapErr(err)
		}
		out = append(out, t)
	}
	return out, rows.Err()
}
