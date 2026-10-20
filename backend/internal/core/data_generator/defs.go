package datagenerator

import subdomain "subscriptions_analyze/internal/subscriptions/domain"

func scenarioDefs() []scenarioDef {
	m, w, y := subdomain.CadenceMonthly, subdomain.CadenceWeekly, subdomain.CadenceYearly
	none := []string{NoiseNone}
	return []scenarioDef{
		// --- положительные ---
		{KindMonthlyFixed, "Ideal monthly subscription, fixed amount", true, m, none, runMonthlyFixed},
		{KindMonthlyDateJitter, "Monthly subscription, charge date shifts by 1-3 days", true, m,
			[]string{NoiseDateJitter, NoiseMissedPayment}, runMonthlyDateJitter},
		{KindMonthlyAmountVariation, "Monthly subscription, small amount variations", true, m,
			[]string{NoiseAmountVariation, NoiseMissedPayment}, runMonthlyAmountVariation},
		{KindWeeklyFixed, "Weekly subscription, fixed amount", true, w,
			[]string{NoiseDateJitter, NoiseMissedPayment}, runWeeklyFixed},
		{KindYearly, "Yearly subscription (2-3 charges), optional small price bump", true, y,
			[]string{NoisePriceChange}, runYearly},
		{KindMonthlyPriceChange, "Monthly subscription with a 15-30% price increase", true, m,
			[]string{NoisePriceChange}, runMonthlyPriceChange},
		{KindMonthlyMissedPayment, "Monthly subscription with exactly one missed payment", true, m,
			[]string{NoiseMissedPayment}, runMonthlyMissedPayment},
		{KindMonthlyFailedCharge, "Monthly subscription with one FAILED charge and a successful retry", true, m,
			[]string{NoiseFailedCharge}, runMonthlyFailedCharge},
		{KindMerchantNameVariations, "Monthly subscription, merchant name written in several ways", true, m,
			[]string{NoiseMerchantName}, runMerchantNameVariations},

		// --- отрицательные ---
		{KindNegWeeklyVariable, "Weekly-ish purchases with strongly varying amounts", false, "",
			[]string{NoiseDateJitter, NoiseAmountVariation}, runNegWeeklyVariable},
		{KindNegMonthlyVariable, "Exact monthly dates, strongly varying amounts", false, "",
			[]string{NoiseAmountVariation}, runNegMonthlyVariable},
		{KindNegIrregular, "Repeating merchant without stable cadence", false, "",
			none, runNegIrregular},
		{KindNegRandomPurchases, "Completely random purchases", false, "", none, runNegRandomPurchases},
		{KindNegRent, "Rent: fixed monthly amount, NOT a subscription (hard negative)", false, "", none, runNegRent},
		{KindNegUtilities, "Utilities: monthly, variable amount, NOT a subscription (hard negative)", false, "",
			[]string{NoiseDateJitter, NoiseAmountVariation}, runNegUtilities},

		// --- trial ---
		{KindTrial3DThenMonthly, "3-day trial, charge refunded, then monthly subscription", true, m,
			[]string{NoiseRefund}, trialScenario(trialParams{Duration: 3, Refunded: true, Outcome: OutcomeConverted})},
		{KindTrial7DThenMonthly, "7-day trial, charge refunded, then monthly subscription", true, m,
			[]string{NoiseRefund}, trialScenario(trialParams{Duration: 7, Refunded: true, Outcome: OutcomeConverted})},
		{KindTrial14DThenMonthly, "14-day trial, charge NOT refunded, then monthly subscription", true, m,
			none, trialScenario(trialParams{Duration: 14, Refunded: false, Outcome: OutcomeConverted})},
		{KindTrial7DNoRefundThenMonthly, "7-day trial, charge NOT refunded, then monthly subscription", true, m,
			none, trialScenario(trialParams{Duration: 7, Refunded: false, Outcome: OutcomeConverted})},
		{KindTrialCancelled, "7-day trial, refunded, cancelled: no regular charges follow", false, "",
			[]string{NoiseRefund}, trialScenario(trialParams{Duration: 7, Refunded: true, Outcome: OutcomeCancelled})},
		{KindTrialActive14D, "14-day trial still active at dataset end (refunded)", false, "",
			[]string{NoiseRefund}, trialScenario(trialParams{Duration: 14, Refunded: true, Outcome: OutcomeActive})},
		{KindTrialActive7D, "7-day trial still active at dataset end: paid charge expected soon", false, "",
			[]string{NoiseRefund}, trialScenario(trialParams{Duration: 7, Refunded: true, Outcome: OutcomeActive})},
		{KindTrialThenPriceChange, "7-day trial, then monthly subscription with a price increase", true, m,
			[]string{NoiseRefund, NoisePriceChange},
			trialScenario(trialParams{Duration: 7, Refunded: true, Outcome: OutcomeConverted, PriceChange: true})},

		// --- маленькие списания, не являющиеся trial ---
		{KindSmallChargeOnly, "Single tiny charge, nothing else (NOT a trial)", false, "", none, runSmallChargeOnly},
		{KindSmallChargeRefundOnly, "Tiny charge + refund, nothing else (NOT a trial)", false, "",
			[]string{NoiseRefund}, runSmallChargeRefundOnly},
		{KindSmallChargeRepeatedRandom, "Tiny charge, another a week later, then random purchases (NOT a trial)", false, "",
			none, runSmallChargeRepeatedRandom},
	}
}
