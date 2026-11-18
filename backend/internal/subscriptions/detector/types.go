// Package detector ищет подписки в операциях пользователя.
//
// Пакет чистый: не знает про БД и HTTP. Вход - операции пользователя (transactions) и дата «сегодня»,
// выход - кандидаты на подписки с периодичностью, суммой, ростом цены, пробным периодом,
// оценкой уверенности и текстовым объяснением. Сохранением кандидатов занимается вызывающий код.
//
// Как это работает (подробности - в комментариях к функциям):
//  1. Учитываются только завершённые списания (COMPLETED + DEBIT); возвраты (CREDIT) нужны лишь для
//     распознавания пробного периода.
//  2. Операции группируются по нормализованному названию получателя; затем «осколки» одного получателя
//     с разным написанием склеиваются (общие слова в названии либо строгая периодичность вместе).
//  3. Для каждой группы подбирается периодичность (неделя, месяц, год): даты должны ложиться на сетку
//     с допуском, пропущенные платежи допустимы, «брошенные» ряды отбрасываются.
//  4. Суммы должны быть стабильны (небольшой разброс) либо иметь одну ступень роста цены.
//  5. Аренда и коммунальные платежи отсекаются по категории операции.
//  6. Тестовое списание (≤ 10 ₽, ≤ 1 $ и т. п.) перед платным рядом - пробный период (is_trial = false, сведения
//     о нём - в Trial); одно свежее тестовое списание с возвратом - активный пробный период.
package detector

import (
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	subdomain "subscriptions_analyze/internal/subscriptions/domain"
)

// Config - параметры детектора. DefaultConfig даёт значения по умолчанию.
type Config struct {
	// AsOf - «сегодня» (UTC, только дата). От неё зависят активный пробный период и отсев «брошенных» рядов.
	// Нулевое значение - дата самой поздней операции.
	AsOf time.Time

	// TinyChargeMax - тестовое списание не больше этой суммы (в единицах валюты, по кодам валют)
	// считается пробным; для валют, которых нет в карте, действует TinyChargeMaxDefault.
	// Подписки дешевле этого порога детектор не находит.
	TinyChargeMax        map[string]decimal.Decimal
	TinyChargeMaxDefault decimal.Decimal
	// TinyChargeShare - и не больше этой доли обычной суммы подписки.
	TinyChargeShare float64
	// MaxTrialDays - максимальный интервал от тестового списания до первого платного.
	MaxTrialDays int
	// ActiveTrialDays - насколько свежим должно быть тестовое списание, чтобы считаться активным пробным периодом.
	ActiveTrialDays int
	// RefundWindowDays - в течение скольких дней после тестового списания ищется возврат.
	RefundWindowDays int

	// ExcludedCategories - категории, платежи которых не бывают подписками (аренда, коммуналка).
	ExcludedCategories []string
	// AmountTolerance - допустимый разброс суммы вокруг типичной (0.10 = ±10 %).
	AmountTolerance float64
	// MinConfidence - кандидаты с меньшей уверенностью отбрасываются.
	MinConfidence float64
}

// DefaultConfig возвращает настройки по умолчанию для даты asOf.
func DefaultConfig(asOf time.Time) Config {
	return Config{
		AsOf: asOf,
		TinyChargeMax: map[string]decimal.Decimal{
			"RUB": decimal.NewFromInt(10), "USD": decimal.NewFromInt(1), "EUR": decimal.NewFromInt(1), "GBP": decimal.NewFromInt(1),
		},
		TinyChargeMaxDefault: decimal.NewFromInt(1),
		TinyChargeShare:      0.25,
		MaxTrialDays:         31,
		ActiveTrialDays:      14,
		RefundWindowDays:     3,
		ExcludedCategories:   []string{"housing", "utilities"},
		AmountTolerance:      0.10,
		MinConfidence:        0.60,
	}
}

// Charge - списание, вошедшее в кандидата (для записи в историю сумм).
type Charge struct {
	TransactionID uuid.UUID
	CardID        uuid.UUID
	Date          time.Time
	Amount        decimal.Decimal
	Currency      string
	// TrialProbe - тестовое списание пробного периода (не входит в регулярный ряд).
	TrialProbe bool
}

// Trial - сведения о пробном периоде.
type Trial struct {
	// Active - пробный период идёт сейчас (платных списаний ещё не было).
	Active bool
	// DurationDays - длительность: для завершённого - интервал от тестового до первого платного списания,
	// для активного - ожидаемая (оценка по стандартным 3, 7, 14 дням).
	DurationDays      int
	ProbeAmount       decimal.Decimal
	Refunded          bool
	StartDate         time.Time
	ExpectedPaidStart time.Time
}

// Candidate - найденная подписка.
type Candidate struct {
	// MerchantName - название для показа (самое частое написание в операциях); MerchantNames - все написания.
	MerchantName  string
	MerchantNames []string
	Category      string

	Cadence subdomain.Cadence
	// Amount - текущая сумма списания; PreviousAmount - прежняя, если цена выросла.
	Amount         decimal.Decimal
	PreviousAmount *decimal.Decimal
	Currency       string
	// CardID - карта, с которой чаще всего списывалось.
	CardID uuid.UUID

	// IsTrial - активный пробный период (платных списаний ещё не было). Завершённый пробный период
	// отражён только в Trial.
	IsTrial bool
	Trial   *Trial

	Confidence  float64 // 0..1
	Explanation string

	FirstSeen    time.Time
	LastSeen     time.Time
	NextExpected time.Time

	// PaymentsCount - число регулярных платежей; MissedCount - пропущенные платежи внутри ряда.
	PaymentsCount int
	MissedCount   int
	// Charges - все списания кандидата по возрастанию даты (с тестовыми, если пробный период распознан).
	Charges []Charge
}
