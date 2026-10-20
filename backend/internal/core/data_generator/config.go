// Package datagenerator создаёт синтетическую историю банковских операций и ground truth
// для проверки алгоритма обнаружения подписок.
//
// Пакет не зависит от БД: Generate возвращает Dataset в памяти, запись в БД выполняет
// подпакет store (через существующие репозитории), запись в файлы — WriteFiles.
package datagenerator

import (
	"errors"
	"fmt"
	"time"

	"github.com/shopspring/decimal"
)

// NoiseConfig — параметры контролируемого шума. Каждый параметр применяется
// только в тех сценариях, которые его явно допускают (см. scenarioDef.Noise).
type NoiseConfig struct {
	// DateJitterDays — максимальное смещение даты списания (±дней). Диапазон 0..3.
	// В сценарии MONTHLY_DATE_JITTER значение приводится к диапазону 1..3,
	// в недельных — ограничивается ±1.
	DateJitterDays int
	// AmountVariation — относительный разброс суммы (0.05 = ±5%). Диапазон 0..0.08,
	// чтобы подписка с «небольшим изменением суммы» оставалась подпиской (CV < 0.05).
	AmountVariation float64
	// MissedPaymentProbability — вероятность пропуска одного платежа в допускающих сценариях.
	MissedPaymentProbability float64
	// MerchantNameVariation — вероятность использовать альтернативное написание
	// названия в сценарии MERCHANT_NAME_VARIATIONS.
	MerchantNameVariation float64
}

// Config — полная конфигурация генерации. Одинаковый Config → одинаковый Dataset.
type Config struct {
	Seed      int64
	StartDate time.Time // включительно, UTC, только дата
	EndDate   time.Time // включительно, UTC, только дата
	Users     int
	Currency  string

	// Диапазон числа мерчантов (сценариев) на пользователя.
	MerchantsMin int
	MerchantsMax int

	// Допустимые суммы тестового списания в trial-сценариях (выбирается случайно).
	TrialChargeAmounts []decimal.Decimal

	Noise NoiseConfig
}

// Date строит дату в UTC без времени.
func Date(y int, m time.Month, d int) time.Time {
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

// SmallConfig — быстрый набор для локальной разработки: 10 пользователей, 12 месяцев.
func SmallConfig(seed int64) Config {
	return Config{
		Seed:               seed,
		StartDate:          Date(2025, time.January, 1),
		EndDate:            Date(2026, time.January, 1),
		Users:              10,
		Currency:           "RUB",
		MerchantsMin:       10,
		MerchantsMax:       20,
		TrialChargeAmounts: []decimal.Decimal{decimal.RequireFromString("1.00")},
		Noise:              defaultNoise(),
	}
}

// LargeConfig — нагрузочный набор: 1000 пользователей, 24 месяца.
func LargeConfig(seed int64) Config {
	c := SmallConfig(seed)
	c.StartDate = Date(2024, time.January, 1)
	c.Users = 1000
	c.TrialChargeAmounts = []decimal.Decimal{
		decimal.RequireFromString("0.01"),
		decimal.RequireFromString("1.00"),
		decimal.RequireFromString("10.00"),
	}
	return c
}

func defaultNoise() NoiseConfig {
	return NoiseConfig{
		DateJitterDays:           2,
		AmountVariation:          0.05,
		MissedPaymentProbability: 0.03,
		MerchantNameVariation:    0.6,
	}
}

// Validate проверяет конфигурацию.
func (c Config) Validate() error {
	var errs []error
	if c.Users < 1 {
		errs = append(errs, errors.New("users must be >= 1"))
	}
	if c.StartDate.IsZero() || c.EndDate.IsZero() {
		errs = append(errs, errors.New("start and end dates are required"))
	} else {
		if !c.EndDate.After(c.StartDate) {
			errs = append(errs, errors.New("end date must be after start date"))
		}
		if daysBetween(c.StartDate, c.EndDate) < 180 {
			errs = append(errs, errors.New("date range must be at least 180 days"))
		}
	}
	if len(c.Currency) != 3 {
		errs = append(errs, fmt.Errorf("currency must be a 3-letter code, got %q", c.Currency))
	}
	if c.MerchantsMin < 1 || c.MerchantsMax < c.MerchantsMin {
		errs = append(errs, fmt.Errorf("invalid merchants range %d..%d", c.MerchantsMin, c.MerchantsMax))
	}
	if len(c.TrialChargeAmounts) == 0 {
		errs = append(errs, errors.New("at least one trial charge amount is required"))
	}
	for _, a := range c.TrialChargeAmounts {
		if a.Sign() <= 0 {
			errs = append(errs, fmt.Errorf("trial charge must be positive, got %s", a))
		}
	}
	n := c.Noise
	if n.DateJitterDays < 0 || n.DateJitterDays > 3 {
		errs = append(errs, fmt.Errorf("date jitter must be 0..3, got %d", n.DateJitterDays))
	}
	if n.AmountVariation < 0 || n.AmountVariation > 0.08 {
		errs = append(errs, fmt.Errorf("amount variation must be 0..0.08, got %v", n.AmountVariation))
	}
	if n.MissedPaymentProbability < 0 || n.MissedPaymentProbability > 0.2 {
		errs = append(errs, fmt.Errorf("missed payment probability must be 0..0.2, got %v", n.MissedPaymentProbability))
	}
	if n.MerchantNameVariation < 0 || n.MerchantNameVariation > 1 {
		errs = append(errs, fmt.Errorf("merchant name variation must be 0..1, got %v", n.MerchantNameVariation))
	}
	return errors.Join(errs...)
}
