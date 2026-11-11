package datagenerator

import (
	"fmt"
	"math/rand/v2"

	"github.com/google/uuid"

	carddomain "subscriptions_analyze/internal/cards/domain"
)

const (
	// Сколько карт получает пользователь при генерации.
	cardsPerUserMin = 1
	cardsPerUserMax = 3

	// cardSeedSalt отделяет RNG карт от RNG транзакций: добавление/изменение логики
	// карт не меняет сами операции пользователя.
	cardSeedSalt uint64 = 0x9E3779B97F4A7C15
)

type weighted[T any] struct {
	v T
	w int
}

func pickWeighted[T any](rng *rand.Rand, items []weighted[T]) T {
	total := 0
	for _, it := range items {
		total += it.w
	}
	n := rng.IntN(total)
	for _, it := range items {
		if n < it.w {
			return it.v
		}
		n -= it.w
	}
	return items[len(items)-1].v
}

var (
	cardTypeWeights = []weighted[carddomain.CardType]{
		{carddomain.CardTypeDebit, 70}, {carddomain.CardTypeCredit, 25}, {carddomain.CardTypePrepaid, 5},
	}
	paymentSystemWeights = []weighted[carddomain.PaymentSystem]{
		{carddomain.PaymentSystemMir, 50}, {carddomain.PaymentSystemVisa, 30}, {carddomain.PaymentSystemMastercard, 20},
	}
	bankWeights = []weighted[string]{
		{"Т-Банк", 60}, {"Сбербанк", 20}, {"Альфа-Банк", 20},
	}
	// Названия для некредитных карт; кредитная всегда «Кредитка».
	debitCardNames = []string{"Зарплатная", "Накопительная", "Для подписок"}
)

// newCardRNG возвращает RNG карт пользователя с индексом idx, независимый от RNG транзакций.
func newCardRNG(seed int64, idx int) *rand.Rand {
	return rand.New(rand.NewPCG(uint64(seed)^cardSeedSalt, uint64(idx)+1))
}

// GenerateCards создаёт n синтетических карт пользователя (is_synthetic = true).
// Первая карта — по умолчанию. Полный номер не создаётся: только последние 4 цифры,
// уникальные в пределах результата. Детерминирована по состоянию rng.
func GenerateCards(rng *rand.Rand, userID uuid.UUID, n int) []carddomain.Card {
	return GenerateCardsExcluding(rng, userID, n, nil, nil)
}

// GenerateCardsExcluding — то же, но не повторяет уже занятые последние 4 цифры и названия
// (карты, которые у пользователя уже есть). Входные карты не изменяются.
func GenerateCardsExcluding(rng *rand.Rand, userID uuid.UUID, n int, takenDigits, takenNames map[string]bool) []carddomain.Card {
	ids := randReader{rng}
	usedDigits := map[string]bool{}
	usedNames := map[string]bool{}
	for k := range takenDigits {
		usedDigits[k] = true
	}
	for k := range takenNames {
		usedNames[k] = true
	}

	cards := make([]carddomain.Card, 0, n)
	for i := 0; i < n; i++ {
		digits := fmt.Sprintf("%04d", rng.IntN(10000))
		for usedDigits[digits] {
			digits = fmt.Sprintf("%04d", rng.IntN(10000))
		}
		usedDigits[digits] = true

		typ := pickWeighted(rng, cardTypeWeights)
		bank := "Т-Банк" // первая карта всегда основного банка
		if i > 0 {
			bank = pickWeighted(rng, bankWeights)
		}
		name := pickCardName(rng, typ, usedNames)

		cards = append(cards, carddomain.Card{
			ID:            newID(ids),
			UserID:        userID,
			CardNumber:    digits,
			CardType:      typ,
			PaymentSystem: pickWeighted(rng, paymentSystemWeights),
			BankName:      bank,
			CardName:      name,
			IsDefault:     i == 0,
			IsActive:      true,
			IsSynthetic:   true,
			// По умолчанию карта привязана (dev-эндпоинты /synthetic/*). Заготовки при регистрации
			// помечаются is_linked=false вызывающим кодом.
			IsLinked: true,
		})
	}
	return cards
}

func pickCardName(rng *rand.Rand, typ carddomain.CardType, used map[string]bool) *string {
	var cands []string
	if typ == carddomain.CardTypeCredit {
		cands = []string{"Кредитка"}
	} else {
		cands = debitCardNames
	}
	var free []string
	for _, n := range cands {
		if !used[n] {
			free = append(free, n)
		}
	}
	if len(free) == 0 {
		return nil // имена закончились — карта без пользовательского названия
	}
	name := free[rng.IntN(len(free))]
	used[name] = true
	return &name
}
