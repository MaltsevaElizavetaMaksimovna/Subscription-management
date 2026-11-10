package com.example.mobile.subscriptions.domain.model

import java.time.LocalDate
import java.time.temporal.ChronoUnit
import kotlin.math.abs
import kotlin.math.roundToInt

sealed interface SubscriptionAlert {
    data class PriceIncreased(
        val previous: Double,
        val current: Double,
        val currency: String
    ) : SubscriptionAlert {
        val delta: Double get() = current - previous
        val percent: Int
            get() = if (previous > 0.0) ((current - previous) / previous * 100).roundToInt() else 0
    }

    data class PaymentMissed(val expectedDate: LocalDate) : SubscriptionAlert

    data class TrialEnding(val until: LocalDate, val daysLeft: Long) : SubscriptionAlert
}

fun SubscriptionDTO.isPaymentMissed(today: LocalDate): Boolean =
    next_expected_date.isBefore(today.minusDays(OVERDUE_GRACE_DAYS))

fun buildAlerts(
    subscription: SubscriptionDTO,
    history: List<HistoryItem>,
    today: LocalDate
): List<SubscriptionAlert> {
    if (subscription.state != SubscriptionState.ACTIVE &&
        subscription.state != SubscriptionState.HIDDEN
    ) return emptyList()

    val alerts = mutableListOf<SubscriptionAlert>()
    val next = subscription.next_expected_date
    val missed = subscription.isPaymentMissed(today)

    if (missed) {
        alerts += SubscriptionAlert.PaymentMissed(next)
    }

    val previous = subscription.previous_amount
    if (subscription.isPriceIncreased &&
        previous != null &&
        !hasTwoChargesAtCurrentPrice(subscription, history)
    ) {
        alerts += SubscriptionAlert.PriceIncreased(
            previous = previous,
            current = subscription.amount,
            currency = subscription.currency
        )
    }

    if (subscription.isTrial && !missed && !next.isBefore(today)) {
        alerts += SubscriptionAlert.TrialEnding(
            until = next,
            daysLeft = ChronoUnit.DAYS.between(today, next)
        )
    }

    return alerts
}

private fun hasTwoChargesAtCurrentPrice(
    subscription: SubscriptionDTO,
    history: List<HistoryItem>
): Boolean {
    val lastTwo = history
        .filter { it.source != HistorySource.CORRECTED && it.currency == subscription.currency }
        .sortedByDescending { it.chargedAt }
        .take(2)
    return lastTwo.size == 2 && lastTwo.all { abs(it.amount - subscription.amount) < 0.005 }
}