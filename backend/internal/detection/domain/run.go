// Package domain модуля detection: запуски поиска подписок и порт их хранилища.
package domain

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
)

// ErrNotFound - запуск не найден (или не в том состоянии, из которого разрешён переход).
var ErrNotFound = errors.New("detection: not found")

// Status - состояние запуска.
type Status string

const (
	StatusQueued  Status = "queued"
	StatusRunning Status = "running"
	StatusDone    Status = "done"
	StatusFailed  Status = "failed"
)

// Active сообщает, что запуск ещё не завершён.
func (s Status) Active() bool { return s == StatusQueued || s == StatusRunning }

// Run - таблица detection_runs. Found и FinishedAt заполнены только у завершённых запусков,
// Error - только у failed (текст без технических подробностей).
type Run struct {
	ID         uuid.UUID
	UserID     uuid.UUID
	CardID     *uuid.UUID
	Status     Status
	StartedAt  time.Time
	FinishedAt *time.Time
	Found      *int
	Error      *string
}

// RunRepository - порт хранилища запусков. Все выборки ограничены userID владельца.
type RunRepository interface {
	// CreateIfNoActive вставляет запуск queued. Если у пользователя уже есть активный запуск,
	// ничего не вставляет и возвращает created=false (гонку решает частичный уникальный индекс).
	CreateIfNoActive(ctx context.Context, r *Run) (created bool, err error)
	// GetActive - активный (queued/running) запуск пользователя или ErrNotFound.
	GetActive(ctx context.Context, userID uuid.UUID) (*Run, error)
	// GetLatest - последний по started_at запуск пользователя или ErrNotFound.
	GetLatest(ctx context.Context, userID uuid.UUID) (*Run, error)
	// Claim переводит запуск queued -> running и возвращает его. Не queued - ErrNotFound.
	Claim(ctx context.Context, id uuid.UUID) (*Run, error)
	// Finish: running -> done. Запуск не running (например, сброшен) - ErrNotFound.
	Finish(ctx context.Context, id uuid.UUID, found int, at time.Time) error
	// Fail: queued/running -> failed. Уже завершённый запуск не меняется (ErrNotFound).
	Fail(ctx context.Context, id uuid.UUID, msg string, at time.Time) error
	// FailAllActive помечает failed все активные запуски (сброс «зависших» при старте).
	FailAllActive(ctx context.Context, msg string, at time.Time) (int64, error)
}
