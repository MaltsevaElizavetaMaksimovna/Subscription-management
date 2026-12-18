// Package domain модуля cards: банковские карты пользователя и порт доступа к данным.
package domain

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
)

var (
	ErrNotFound = errors.New("cards: not found")
	ErrConflict = errors.New("cards: conflict")
)

type CardType string

const (
	CardTypeDebit   CardType = "debit"
	CardTypeCredit  CardType = "credit"
	CardTypePrepaid CardType = "prepaid"
)

func (t CardType) Valid() bool {
	switch t {
	case CardTypeDebit, CardTypeCredit, CardTypePrepaid:
		return true
	}
	return false
}

type PaymentSystem string

const (
	PaymentSystemVisa       PaymentSystem = "visa"
	PaymentSystemMastercard PaymentSystem = "mastercard"
	PaymentSystemMir        PaymentSystem = "mir"
)

func (p PaymentSystem) Valid() bool {
	switch p {
	case PaymentSystemVisa, PaymentSystemMastercard, PaymentSystemMir:
		return true
	}
	return false
}

// Card — таблица cards. Полный номер карты не хранится: только последние 4 цифры.
type Card struct {
	ID            uuid.UUID     `json:"id"`
	UserID        uuid.UUID     `json:"user_id"`
	CardNumber    string        `json:"card_number"` // последние 4 цифры
	CardType      CardType      `json:"card_type"`
	PaymentSystem PaymentSystem `json:"payment_system"`
	BankName      string        `json:"bank_name"`
	CardName      *string       `json:"card_name,omitempty"`
	IsDefault     bool          `json:"is_default"`
	IsActive      bool          `json:"is_active"`
	IsSynthetic   bool          `json:"is_synthetic"`
	IsLinked      bool          `json:"is_linked"` // привязана пользователем (непривязанные видны только в /cards/available)
	LinkedAt      *time.Time    `json:"linked_at,omitempty"`
	CreatedAt     time.Time     `json:"created_at"`
	UpdatedAt     time.Time     `json:"updated_at"`
}

// CardUpdate — частичное обновление карты (nil — поле не меняется).
type CardUpdate struct {
	CardName *string
	CardType *CardType
	IsActive *bool
}

// CardRepository — порт хранилища карт. Все операции ограничены userID владельца.
type CardRepository interface {
	// Create сохраняет карту. Если IsDefault=true, вызывающий обязан сначала снять
	// флаг с прежней карты по умолчанию (иначе сработает частичный UNIQUE-индекс → ErrConflict).
	Create(ctx context.Context, c *Card) error
	GetByID(ctx context.Context, userID, id uuid.UUID) (*Card, error)
	// ListByUser возвращает карты пользователя; onlyActive=true отбрасывает деактивированные.
	ListByUser(ctx context.Context, userID uuid.UUID, onlyActive bool) ([]Card, error)
	Update(ctx context.Context, userID, id uuid.UUID, u CardUpdate) error
	// SetDefault делает карту картой по умолчанию (снимая флаг с остальных).
	// Выполняйте внутри транзакции (TxManager.WithTx), чтобы операция была атомарной.
	SetDefault(ctx context.Context, userID, id uuid.UUID) error
	// ListLinked возвращает привязанные карты пользователя (is_linked); onlyActive=true отбрасывает деактивированные.
	ListLinked(ctx context.Context, userID uuid.UUID, onlyActive bool) ([]Card, error)
	// ListAvailable возвращает карты, доступные для привязки: синтетические, не привязанные (в том числе удалённые
	// пользователем - их можно привязать снова). Ручные карты сюда не попадают.
	ListAvailable(ctx context.Context, userID uuid.UUID) ([]Card, error)
	// Link привязывает карту (is_linked, is_active = true, linked_at = now) и возвращает её. Атомарно:
	// ErrNotFound - карта чужая, не найдена или не из доступных; ErrConflict - уже привязана.
	Link(ctx context.Context, userID, id uuid.UUID) (*Card, error)
	// DeactivateAndUnlink деактивирует и отвязывает привязанную карту (операции остаются) и удаляет все
	// подписки пользователя с этой картой вместе с их историей сумм. Возвращает число удалённых подписок.
	// ErrNotFound - карта чужая, не найдена или не привязана. Выполняйте внутри транзакции.
	DeactivateAndUnlink(ctx context.Context, userID, id uuid.UUID) (deletedSubscriptions int64, err error)
	// SoftDelete деактивирует карту (is_active=false, is_default=false): история операций сохраняется.
	SoftDelete(ctx context.Context, userID, id uuid.UUID) error
	// DeleteSyntheticByUser физически удаляет синтетические карты пользователя,
	// на которые не ссылаются операции. Возвращает число удалённых.
	DeleteSyntheticByUser(ctx context.Context, userID uuid.UUID) (int64, error)
}
