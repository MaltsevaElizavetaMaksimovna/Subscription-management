package com.example.mobile.subscriptions.domain.model

import java.time.LocalDate
import java.time.temporal.ChronoUnit

private const val MAX_CYCLES = 1_000L

data class NextCharge(
    val date: LocalDate,
    val daysUntil: Long
)

fun LocalDate.plusCadence(cadence: Cadence, cycles: Long): LocalDate = when (cadence) {
    Cadence.WEEKLY -> plusWeeks(cycles)
    Cadence.MONTHLY -> plusMonths(cycles)
    Cadence.YEARLY -> plusYears(cycles)
}

fun buildNextCharge(subscription: SubscriptionDTO, today: LocalDate): NextCharge? {
    if (subscription.state != SubscriptionState.ACTIVE &&
        subscription.state != SubscriptionState.HIDDEN
    ) return null

    val anchor = subscription.next_expected_date
    val threshold = today.minusDays(OVERDUE_GRACE_DAYS)

    var cycles = 0L
    var date = anchor
    while (date.isBefore(threshold) && cycles < MAX_CYCLES) {
        cycles++
        date = anchor.plusCadence(subscription.cadence, cycles)
    }

    return NextCharge(date = date, daysUntil = ChronoUnit.DAYS.between(today, date))
}