package datagenerator

import (
	"github.com/shopspring/decimal"
)

// Merchant — запись каталога генератора. Каталог — конфигурация генератора,
// а не часть схемы БД. Является ли мерчант подпиской, определяется сценарием
// конкретного пользователя, а не каталогом.
type Merchant struct {
	Name          string
	Category      string
	TypicalAmount decimal.Decimal
	// NameVariants — альтернативные написания (для MERCHANT_NAME_VARIATIONS).
	NameVariants []string
	// Supports — сценарии, в которых мерчант может участвовать.
	Supports []ScenarioKind
}

func (m Merchant) supports(k ScenarioKind) bool {
	for _, s := range m.Supports {
		if s == k {
			return true
		}
	}
	return false
}

func concat(groups ...[]ScenarioKind) []ScenarioKind {
	var out []ScenarioKind
	for _, g := range groups {
		out = append(out, g...)
	}
	return out
}

var (
	kindsMonthlySub = []ScenarioKind{
		KindMonthlyFixed, KindMonthlyDateJitter, KindMonthlyAmountVariation,
		KindMonthlyPriceChange, KindMonthlyMissedPayment, KindMonthlyFailedCharge,
	}
	kindsTrial = []ScenarioKind{
		KindTrial3DThenMonthly, KindTrial7DThenMonthly, KindTrial14DThenMonthly,
		KindTrial7DNoRefundThenMonthly, KindTrialCancelled,
		KindTrialActive14D, KindTrialActive7D, KindTrialThenPriceChange,
	}
	kindsNameVariation = []ScenarioKind{KindMerchantNameVariations}
	kindsWeekly        = []ScenarioKind{KindWeeklyFixed}
	kindsYearly        = []ScenarioKind{KindYearly}
	kindsWeeklyBuy     = []ScenarioKind{KindNegWeeklyVariable}
	kindsMonthlyVar    = []ScenarioKind{KindNegMonthlyVariable}
	kindsUtilities     = []ScenarioKind{KindNegUtilities}
	kindsRent          = []ScenarioKind{KindNegRent}
	kindsShopping      = []ScenarioKind{KindNegIrregular, KindNegRandomPurchases}
	kindsSmallCharge   = []ScenarioKind{KindSmallChargeOnly, KindSmallChargeRefundOnly, KindSmallChargeRepeatedRandom}
)

func mk(name, category string, amount int64, variants []string, kinds ...[]ScenarioKind) Merchant {
	return Merchant{
		Name: name, Category: category, TypicalAmount: dec(amount),
		NameVariants: variants, Supports: concat(kinds...),
	}
}

// DefaultCatalog возвращает встроенный каталог мерчантов.
func DefaultCatalog() []Merchant {
	sub := func(name, cat string, amt int64) Merchant {
		return mk(name, cat, amt, nil, kindsMonthlySub, kindsTrial)
	}
	subV := func(name, cat string, amt int64, variants ...string) Merchant {
		return mk(name, cat, amt, variants, kindsMonthlySub, kindsTrial, kindsNameVariation)
	}

	return []Merchant{
		// --- месячные подписки (также trial) ---
		subV("Netflix", "entertainment", 999, "NETFLIX", "NETFLIX.COM", "Netflix.com", "NETFLIX.COM AMSTERDAM"),
		subV("Spotify", "entertainment", 399, "SPOTIFY", "Spotify AB", "SPOTIFY STOCKHOLM"),
		subV("Yandex Plus", "entertainment", 399, "YANDEX PLUS", "Яндекс Плюс", "YANDEX*PLUS"),
		subV("YouTube Premium", "entertainment", 299, "GOOGLE *YOUTUBE", "YOUTUBE PREMIUM", "Google YouTube Premium"),
		subV("Apple iCloud", "software", 149, "APPLE.COM/BILL", "ICLOUD", "iCloud Storage"),
		subV("Okko", "entertainment", 499, "OKKO", "Okko.tv", "OKKO MEDIA"),
		sub("ivi", "entertainment", 399),
		sub("Kion", "entertainment", 299),
		sub("Wink", "entertainment", 349),
		sub("Premier", "entertainment", 399),
		sub("Sber Prime", "shopping", 299),
		sub("Boosty", "entertainment", 500),
		sub("Notion", "software", 800),
		sub("Microsoft 365", "software", 599),
		sub("ChatGPT Plus", "software", 1990),
		sub("GitHub Copilot", "software", 900),
		sub("Telegram Premium", "software", 299),
		sub("VK Music", "entertainment", 249),
		sub("Zvuk", "entertainment", 299),
		sub("Litres", "entertainment", 399),
		sub("MyBook", "entertainment", 399),
		sub("Duolingo Plus", "education", 599),
		sub("Skyeng", "education", 2990),
		sub("FitMarket Gym", "health", 3500),
		sub("Headspace", "health", 699),
		sub("Strava", "sports", 349),

		// --- недельные подписки ---
		mk("Game Service Pro", "entertainment", 199, nil, kindsWeekly),
		mk("Fitness Weekly", "health", 299, nil, kindsWeekly),
		mk("Daily News Digest", "media", 149, nil, kindsWeekly),
		mk("Food Delivery Club", "food", 199, nil, kindsWeekly),
		mk("Car Sharing Pass", "transport", 499, nil, kindsWeekly),
		mk("Language Cards Weekly", "education", 249, nil, kindsWeekly),

		// --- годовые подписки ---
		mk("Adobe Creative Cloud", "software", 12990, nil, kindsYearly),
		mk("Dropbox Plus", "software", 2990, nil, kindsYearly),
		mk("Cloud Storage Pro", "software", 2990, nil, kindsYearly),
		mk("Kaspersky", "software", 2490, nil, kindsYearly),
		mk("Domain Registrar", "software", 1190, nil, kindsYearly),
		mk("Strava Annual", "sports", 4990, nil, kindsYearly),

		// --- регулярные покупки (не подписки), недельные ---
		mk("Coffee Shop", "food", 350, nil, kindsWeeklyBuy, kindsSmallCharge),
		mk("Bakery Fresh", "food", 250, nil, kindsWeeklyBuy),
		mk("Lunch Place", "food", 450, nil, kindsWeeklyBuy),
		mk("Yandex Go", "transport", 400, nil, kindsWeeklyBuy),
		mk("Gas Station Lukoil", "transport", 2200, nil, kindsWeeklyBuy),
		mk("Magnit", "food", 800, nil, kindsWeeklyBuy),

		// --- ежемесячные даты, сильно меняющиеся суммы ---
		mk("Apteka.ru", "health", 600, nil, kindsMonthlyVar),
		mk("Wildberries", "shopping", 1500, nil, kindsMonthlyVar, kindsShopping),
		mk("Ozon", "shopping", 1500, nil, kindsMonthlyVar, kindsShopping),
		mk("Decathlon", "sports", 3000, nil, kindsMonthlyVar, kindsShopping),
		mk("Beauty Salon Aura", "personal_care", 2500, nil, kindsMonthlyVar),
		mk("Pet Shop Zoo", "shopping", 1200, nil, kindsMonthlyVar),

		// --- коммуналка (переменная сумма, регулярно, НЕ подписка) ---
		mk("ЖКХ Квартплата", "utilities", 5200, nil, kindsUtilities),
		mk("Мосэнергосбыт", "utilities", 1800, nil, kindsUtilities),
		mk("Мосводоканал", "utilities", 900, nil, kindsUtilities),
		mk("Газпром межрегионгаз", "utilities", 700, nil, kindsUtilities),

		// --- аренда (фиксированная сумма, регулярно, НЕ подписка) ---
		mk("Арендодатель Иванов И.", "housing", 45000, nil, kindsRent),
		mk("Landlord Petrov", "housing", 38000, nil, kindsRent),
		mk("Parking Spot Rent", "housing", 5000, nil, kindsRent),

		// --- нерегулярные покупки ---
		mk("Amazon", "shopping", 3000, nil, kindsShopping),
		mk("IKEA", "shopping", 4500, nil, kindsShopping),
		mk("Zara", "shopping", 3500, nil, kindsShopping),
		mk("Leroy Merlin", "shopping", 5000, nil, kindsShopping),
		mk("DNS Shop", "electronics", 12000, nil, kindsShopping),
		mk("Lamoda", "shopping", 4000, nil, kindsShopping),
		mk("M.Video", "electronics", 15000, nil, kindsShopping),
		mk("Booking.com", "travel", 9000, nil, kindsShopping),
		mk("AliExpress", "shopping", 1200, nil, kindsShopping),
		mk("H&M", "shopping", 3000, nil, kindsShopping),
		mk("Uniqlo", "shopping", 3500, nil, kindsShopping),

		// --- мерчанты для «похожих на trial» небольших списаний ---
		mk("Service X", "software", 500, nil, kindsSmallCharge),
		mk("Parking City", "transport", 200, nil, kindsSmallCharge),
		mk("Online Store 24", "shopping", 800, nil, kindsSmallCharge),
		mk("Press Kiosk", "media", 150, nil, kindsSmallCharge),
		mk("Car Wash Express", "transport", 700, nil, kindsSmallCharge),
		mk("Mobile Top-up", "utilities", 300, nil, kindsSmallCharge),
		mk("Vending Snacks", "food", 120, nil, kindsSmallCharge),
	}
}
