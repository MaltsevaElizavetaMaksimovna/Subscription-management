package com.example.mobile.subscriptions.domain.model

import java.time.LocalDate

private const val WEEKLY_FACTS = 10
private const val MONTHLY_FACTS = 6
private const val YEARLY_FACTS = 4

data class PricePoint(
    val date: LocalDate,
    val amount: Double,
    val isForecast: Boolean = false
)

data class PriceSeries(
    val cadence: Cadence,
    val currency: String,
    val points: List<PricePoint>
)

private fun factsLimit(cadence: Cadence): Int = when (cadence) {
    Cadence.WEEKLY -> WEEKLY_FACTS
    Cadence.MONTHLY -> MONTHLY_FACTS
    Cadence.YEARLY -> YEARLY_FACTS
}

fun buildPriceSeries(
    subscription: SubscriptionDTO,
    history: List<HistoryItem>,
    nextCharge: NextCharge?
): PriceSeries? {
    val facts = history
        .filter { it.source != HistorySource.CORRECTED && it.currency == subscription.currency }
        .sortedBy { it.chargedAt }
        .takeLast(factsLimit(subscription.cadence))
        .map { PricePoint(date = it.chargedAt, amount = it.amount) }

    if (facts.size < 2) return null

    val forecast = nextCharge
        ?.takeIf { it.date.isAfter(facts.last().date) }
        ?.let { PricePoint(date = it.date, amount = subscription.amount, isForecast = true) }

    return PriceSeries(
        cadence = subscription.cadence,
        currency = subscription.currency,
        points = facts + listOfNotNull(forecast)
    )
}