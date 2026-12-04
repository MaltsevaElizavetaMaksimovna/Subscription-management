// Package usecase модуля cards: управление банковскими картами пользователя.
package usecase

import (
	"context"
	"log/slog"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"

	"subscriptions_analyze/internal/cards/domain"
	detdomain "subscriptions_analyze/internal/detection/domain"
	"subscriptions_analyze/internal/platform/validation"
)

const (
	// MaxCardsPerUser — общий предел карт (включая деактивированные) на пользователя.
	MaxCardsPerUser = 20

	defaultBank    = "Т-Банк"
	maxBankRunes   = 100
	maxNameRunes   = 100
	defaultCardTyp = domain.CardTypeDebit
	defaultPaySys  = domain.PaymentSystemMir
)

var lastDigitsRe = regexp.MustCompile(`^[0-9]{4}$`)

// TxRunner выполняет fn в одной транзакции БД.
type TxRunner interface {
	WithTx(ctx context.Context, fn func(ctx context.Context) error) error
}

// DetectionStarter запускает поиск подписок после привязки карты (реализует detection/usecase.Service).
type DetectionStarter interface {
	StartForCard(ctx context.Context, userID, cardID uuid.UUID) (*detdomain.Run, error)
}

type Service struct {
	Tx    TxRunner
	Cards domain.CardRepository
	// Detection - необязательный запуск поиска при привязке; nil - карта привязывается без запуска.
	Detection DetectionStarter
	Log       *slog.Logger
}

// CreateInput — ручное добавление карты. CardNumber — ТОЛЬКО последние 4 цифры:
// полный номер карты сервис не принимает и не хранит.
type CreateInput struct {
	CardNumber    string
	CardType      domain.CardType
	PaymentSystem domain.PaymentSystem
	BankName      string
	CardName      *string
	IsDefault     bool
}

// UpdateInput — частичное обновление (nil — не менять).
type UpdateInput struct {
	CardName *string
	CardType *domain.CardType
	IsActive *bool
}

func cleanName(p *string, field string, v *validation.Collector) *string {
	if p == nil {
		return nil
	}
	n := strings.TrimSpace(*p)
	if n == "" {
		v.Add(field, "не может быть пустым")
		return nil
	}
	if utf8.RuneCountInString(n) > maxNameRunes {
		v.Add(field, "слишком длинное название (максимум 100 символов)")
		return nil
	}
	return &n
}

// Create добавляет карту (is_synthetic = false). Первая активная карта пользователя
// автоматически становится картой по умолчанию.
func (s *Service) Create(ctx context.Context, userID uuid.UUID, in CreateInput) (*domain.Card, error) {
	var v validation.Collector
	if !lastDigitsRe.MatchString(in.CardNumber) {
		v.Add("card_number", "укажите только последние 4 цифры номера карты")
	}
	typ := in.CardType
	if typ == "" {
		typ = defaultCardTyp
	} else if !typ.Valid() {
		v.Add("card_type", "допустимые значения: debit, credit, prepaid")
	}
	ps := in.PaymentSystem
	if ps == "" {
		ps = defaultPaySys
	} else if !ps.Valid() {
		v.Add("payment_system", "допустимые значения: visa, mastercard, mir")
	}
	bank := strings.TrimSpace(in.BankName)
	if bank == "" {
		bank = defaultBank
	} else if utf8.RuneCountInString(bank) > maxBankRunes {
		v.Add("bank_name", "слишком длинное название (максимум 100 символов)")
	}
	name := cleanName(in.CardName, "card_name", &v)
	if err := v.Err(); err != nil {
		return nil, err
	}

	var out *domain.Card
	err := s.Tx.WithTx(ctx, func(ctx context.Context) error {
		existing, err := s.Cards.ListByUser(ctx, userID, false)
		if err != nil {
			return err
		}
		if len(existing) >= MaxCardsPerUser {
			return validation.New("card_number", "достигнут лимит карт (максимум 20)")
		}
		hasDefault := false
		for _, c := range existing {
			if c.IsActive && c.IsDefault {
				hasDefault = true
			}
		}
		c := &domain.Card{
			UserID: userID, CardNumber: in.CardNumber, CardType: typ, PaymentSystem: ps, BankName: bank,
			CardName: name, IsActive: true, IsSynthetic: false,
			IsLinked: true, // ручная карта привязана сразу
		}
		if err := s.Cards.Create(ctx, c); err != nil { // создаётся без default — флаг ставится ниже
			return err
		}
		if in.IsDefault || !hasDefault {
			if err := s.Cards.SetDefault(ctx, userID, c.ID); err != nil {
				return err
			}
		}
		out, err = s.Cards.GetByID(ctx, userID, c.ID)
		return err
	})
	return out, err
}

// List — привязанные карты пользователя; includeInactive=false скрывает деактивированные.
func (s *Service) List(ctx context.Context, userID uuid.UUID, includeInactive bool) ([]domain.Card, error) {
	list, err := s.Cards.ListLinked(ctx, userID, !includeInactive)
	if err != nil {
		return nil, err
	}
	if list == nil {
		list = []domain.Card{}
	}
	return list, nil
}

func (s *Service) Get(ctx context.Context, userID, id uuid.UUID) (*domain.Card, error) {
	return s.Cards.GetByID(ctx, userID, id)
}

// Update меняет название, тип и/или статус карты.
func (s *Service) Update(ctx context.Context, userID, id uuid.UUID, in UpdateInput) (*domain.Card, error) {
	var v validation.Collector
	name := cleanName(in.CardName, "card_name", &v)
	if in.CardType != nil && !in.CardType.Valid() {
		v.Add("card_type", "допустимые значения: debit, credit, prepaid")
	}
	if in.CardName == nil && in.CardType == nil && in.IsActive == nil {
		v.Add("body", "укажите хотя бы одно поле: card_name, card_type, is_active")
	}
	if err := v.Err(); err != nil {
		return nil, err
	}
	if err := s.Cards.Update(ctx, userID, id, domain.CardUpdate{CardName: name, CardType: in.CardType, IsActive: in.IsActive}); err != nil {
		return nil, err
	}
	return s.Cards.GetByID(ctx, userID, id)
}

// SetDefault делает активную карту картой по умолчанию.
func (s *Service) SetDefault(ctx context.Context, userID, id uuid.UUID) (*domain.Card, error) {
	err := s.Tx.WithTx(ctx, func(ctx context.Context) error {
		return s.Cards.SetDefault(ctx, userID, id)
	})
	if err != nil {
		return nil, err
	}
	return s.Cards.GetByID(ctx, userID, id)
}

// Available — карты, которые можно привязать (is_linked = false).
func (s *Service) Available(ctx context.Context, userID uuid.UUID) ([]domain.Card, error) {
	list, err := s.Cards.ListAvailable(ctx, userID)
	if err != nil {
		return nil, err
	}
	if list == nil {
		list = []domain.Card{}
	}
	return list, nil
}

// LinkResult - итог привязки: карта и запуск поиска подписок (nil, если запустить не удалось).
type LinkResult struct {
	Card      *domain.Card
	Detection *detdomain.Run
}

// Link привязывает доступную карту и запускает по ней поиск подписок. Если у пользователя нет карты по
// умолчанию, привязанная становится ею. Ошибка запуска поиска не отменяет привязку (она уже зафиксирована):
// она логируется, а клиент может запустить поиск через POST /detection/run.
func (s *Service) Link(ctx context.Context, userID, id uuid.UUID) (*LinkResult, error) {
	var card *domain.Card
	err := s.Tx.WithTx(ctx, func(ctx context.Context) error {
		c, err := s.Cards.Link(ctx, userID, id)
		if err != nil {
			return err
		}
		linked, err := s.Cards.ListLinked(ctx, userID, true)
		if err != nil {
			return err
		}
		hasDefault := false
		for _, l := range linked {
			if l.IsDefault {
				hasDefault = true
			}
		}
		if !hasDefault {
			if err := s.Cards.SetDefault(ctx, userID, c.ID); err != nil {
				return err
			}
			c.IsDefault = true
		}
		card = c
		return nil
	})
	if err != nil {
		return nil, err
	}

	res := &LinkResult{Card: card}
	if s.Detection != nil { // после коммита: воркер должен видеть привязанную карту
		run, err := s.Detection.StartForCard(ctx, userID, card.ID)
		if err != nil {
			s.log().Error("start detection after card link", "user_id", userID, "card_id", card.ID, "error", err)
		} else {
			res.Detection = run
		}
	}
	return res, nil
}

func (s *Service) log() *slog.Logger {
	if s.Log != nil {
		return s.Log
	}
	return slog.Default()
}

// Delete деактивирует и отвязывает карту и удаляет все подписки этой карты вместе с их историей сумм.
// Операции карты сохраняются. Возвращает число удалённых подписок.
func (s *Service) Delete(ctx context.Context, userID, id uuid.UUID) (int64, error) {
	var n int64
	err := s.Tx.WithTx(ctx, func(ctx context.Context) error {
		var err error
		n, err = s.Cards.DeactivateAndUnlink(ctx, userID, id)
		return err
	})
	return n, err
}
