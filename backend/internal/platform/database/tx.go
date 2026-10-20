package database

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// DBTX - общий интерфейс для *pgxpool.Pool и pgx.Tx: репозитории работают
// одинаково и вне транзакции, и внутри неё
type DBTX interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
	SendBatch(ctx context.Context, b *pgx.Batch) pgx.BatchResults
}

// Executor отдаёт репозиториям актуальное «соединение»: транзакцию из контекста,
// если она открыта через TxManager.WithTx, иначе — пул
type Executor interface {
	DB(ctx context.Context) DBTX
}

type txKey struct{}

// TxManager реализует Executor и запускает функции в одной транзакции БД.
// Транзакция передаётся через context, поэтому use case-ам и репозиториям
// разных модулей не нужно знать друг о друге
type TxManager struct{ pool *pgxpool.Pool }

func NewTxManager(pool *pgxpool.Pool) *TxManager { return &TxManager{pool: pool} }

// DB возвращает pgx.Tx из ctx или пул, если транзакция не открыта
func (m *TxManager) DB(ctx context.Context) DBTX {
	if tx, ok := ctx.Value(txKey{}).(pgx.Tx); ok {
		return tx
	}
	return m.pool
}

// WithTx выполняет fn в транзакции: commit при nil, rollback при ошибке
// Вложенный вызов переиспользует уже открытую транзакцию
func (m *TxManager) WithTx(ctx context.Context, fn func(ctx context.Context) error) error {
	if _, ok := ctx.Value(txKey{}).(pgx.Tx); ok {
		return fn(ctx)
	}
	tx, err := m.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }() // no-op после Commit

	if err := fn(context.WithValue(ctx, txKey{}, tx)); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit tx: %w", err)
	}
	return nil
}
