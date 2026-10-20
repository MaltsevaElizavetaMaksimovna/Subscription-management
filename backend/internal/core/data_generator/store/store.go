// Package store сохраняет сгенерированный Dataset в БД через порты доменных модулей.
package store

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"

	carddomain "subscriptions_analyze/internal/cards/domain"
	datagenerator "subscriptions_analyze/internal/core/data_generator"
	txdomain "subscriptions_analyze/internal/transactions/domain"
	userdomain "subscriptions_analyze/internal/users/domain"
)

const batchSize = 2000

// TxRunner выполняет fn в одной транзакции БД (реализуется platform/database.TxManager).
type TxRunner interface {
	WithTx(ctx context.Context, fn func(ctx context.Context) error) error
}

// Store — запись dataset в БД. Зависит только от портов, не от pgx.
type Store struct {
	Tx           TxRunner
	Users        userdomain.UserRepository
	Cards        carddomain.CardRepository
	Merchants    txdomain.MerchantRepository
	Transactions txdomain.TransactionRepository
}

// Stats — что было записано/удалено.
type Stats struct {
	Users        int
	Cards        int
	Merchants    int
	Transactions int
}

// ErrAlreadyLoaded — dataset с тем же seed уже загружен (ID детерминированы).
var ErrAlreadyLoaded = errors.New("dataset already loaded (same seed): run cleanup first or change the seed")

func isConflict(err error) bool {
	return errors.Is(err, userdomain.ErrConflict) ||
		errors.Is(err, carddomain.ErrConflict) ||
		errors.Is(err, txdomain.ErrConflict)
}

// Save записывает пользователей, карты, мерчантов и транзакции одной транзакцией БД:
// либо всё, либо ничего. Существующие данные не изменяются.
func (s *Store) Save(ctx context.Context, ds *datagenerator.Dataset) (Stats, error) {
	var st Stats
	err := s.Tx.WithTx(ctx, func(ctx context.Context) error {
		for i := range ds.Users {
			if err := s.Users.Create(ctx, &ds.Users[i]); err != nil {
				if isConflict(err) {
					return ErrAlreadyLoaded
				}
				return fmt.Errorf("create user %s: %w", ds.Users[i].ID, err)
			}
			st.Users++
		}

		for i := range ds.Cards {
			if err := s.Cards.Create(ctx, &ds.Cards[i]); err != nil {
				if isConflict(err) {
					return ErrAlreadyLoaded
				}
				return fmt.Errorf("create card %s: %w", ds.Cards[i].ID, err)
			}
			st.Cards++
		}

		merchantIDs := map[string]uuid.UUID{}
		for i := range ds.Transactions {
			name := ds.Transactions[i].MerchantName
			id, ok := merchantIDs[name]
			if !ok {
				m, err := s.Merchants.GetOrCreateByName(ctx, name)
				if err != nil {
					return fmt.Errorf("merchant %q: %w", name, err)
				}
				id = m.ID
				merchantIDs[name] = id
			}
			ds.Transactions[i].MerchantID = id
		}
		st.Merchants = len(merchantIDs)

		for start := 0; start < len(ds.Transactions); start += batchSize {
			end := min(start+batchSize, len(ds.Transactions))
			if err := s.Transactions.CreateBatch(ctx, ds.Transactions[start:end]); err != nil {
				if isConflict(err) {
					return ErrAlreadyLoaded
				}
				return err
			}
		}
		st.Transactions = len(ds.Transactions)
		return nil
	})
	if err != nil {
		return Stats{}, err
	}
	return st, nil
}

// Cleanup удаляет synthetic-транзакции и synthetic-карты указанных пользователей, а также
// самих пользователей, если у них не осталось других операций. Реальные данные не затрагиваются.
func (s *Store) Cleanup(ctx context.Context, userIDs []uuid.UUID) (Stats, error) {
	var st Stats
	err := s.Tx.WithTx(ctx, func(ctx context.Context) error {
		for _, id := range userIDs {
			n, err := s.Transactions.DeleteSyntheticByUser(ctx, id)
			if err != nil {
				return err
			}
			st.Transactions += int(n)

			c, err := s.Cards.DeleteSyntheticByUser(ctx, id)
			if err != nil {
				return err
			}
			st.Cards += int(c)

			rest, err := s.Transactions.CountByUser(ctx, id)
			if err != nil {
				return err
			}
			if rest > 0 {
				continue // у пользователя есть несинтетические операции — оставляем
			}
			if err := s.Users.Delete(ctx, id); err != nil {
				if errors.Is(err, userdomain.ErrNotFound) {
					continue
				}
				return err
			}
			st.Users++
		}
		return nil
	})
	if err != nil {
		return Stats{}, err
	}
	return st, nil
}
