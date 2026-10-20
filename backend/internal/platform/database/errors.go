package database

import (
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

const (
	pgUniqueViolation     = "23505"
	pgForeignKeyViolation = "23503"
)

// IsNoRows сообщает, что запрос не вернул строк.
func IsNoRows(err error) bool { return errors.Is(err, pgx.ErrNoRows) }

// IsUniqueViolation сообщает о нарушении UNIQUE-ограничения.
func IsUniqueViolation(err error) bool { return pgCode(err) == pgUniqueViolation }

// IsForeignKeyViolation сообщает о нарушении внешнего ключа.
func IsForeignKeyViolation(err error) bool { return pgCode(err) == pgForeignKeyViolation }

func pgCode(err error) string {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		return pgErr.Code
	}
	return ""
}

// MapErr переводит ошибки pgx в доменные ошибки конкретного модуля:
// no rows → notFound, unique violation → conflict. Остальные возвращаются как есть.
func MapErr(err, notFound, conflict error) error {
	switch {
	case err == nil:
		return nil
	case IsNoRows(err):
		return notFound
	case IsUniqueViolation(err):
		return conflict
	default:
		return err
	}
}
