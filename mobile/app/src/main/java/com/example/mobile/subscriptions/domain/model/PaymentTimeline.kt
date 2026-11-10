package com.example.mobile.subscriptions.domain.model

import java.time.LocalDate
import java.time.temporal.ChronoUnit
import kotlin.math.abs

enum class PaymentKind {
    UPCOMING,
    WAITING,
    PAID,
    MISSED,
    REFUND
}

data class PaymentEntry(
    val key: String,
    val kind: PaymentKind,
    val date: LocalDate,
    val amount: Double?,
    val currency: String,
    val cardLast4: String
)

private const val MAX_SLOTS = 1_000L

private fun daysBetween(a: LocalDate, b: LocalDate): Long = abs(ChronoUnit.DAYS.between(a, b))

fun buildPaymentTimeline(
    subscription: SubscriptionDTO,
    history: List<HistoryItem>,
    transactions: List<Transaction>,
    cardLast4ById: Map<String, String>,
    today: LocalDate
): List<PaymentEntry> {
    fun last4(cardId: String?): String =
        cardId?.let(cardLast4ById::get) ?: subscription.cardLast4

    val facts = history
        .filter { it.source != HistorySource.CORRECTED }
        .sortedBy { it.chargedAt }
    val upper = buildNextCharge(subscription, today)?.date
    val threshold = today.minusDays(OVERDUE_GRACE_DAYS)

    val entries = mutableListOf<PaymentEntry>()
    val usedFacts = mutableSetOf<String>()

    if (upper != null) {
        for (slot in scheduleSlots(subscription, facts.firstOrNull()?.chargedAt, upper)) {
            val match = facts
                .filter {
                    it.id !in usedFacts && daysBetween(
                        slot,
                        it.chargedAt
                    ) <= OVERDUE_GRACE_DAYS
                }
                .minByOrNull { daysBetween(slot, it.chargedAt) }

            when {
                match != null -> {
                    usedFacts += match.id
                    entries += PaymentEntry(
                        key = "h-${match.id}",
                        kind = PaymentKind.PAID,
                        date = slot,
                        amount = match.amount,
                        currency = match.currency,
                        cardLast4 = last4(match.cardId)
                    )
                }

                slot == upper -> entries += PaymentEntry(
                    key = "upcoming-$slot",
                    kind = if (slot.isBefore(today)) PaymentKind.WAITING else PaymentKind.UPCOMING,
                    date = slot,
                    amount = subscription.amount,
                    currency = subscription.currency,
                    cardLast4 = subscription.cardLast4
                )

                slot.isBefore(threshold) -> entries += PaymentEntry(
                    key = "missed-$slot",
                    kind = PaymentKind.MISSED,
                    date = slot,
                    amount = null,
                    currency = subscription.currency,
                    cardLast4 = subscription.cardLast4
                )
            }
        }
    }

    facts.filter { it.id !in usedFacts }.forEach { fact ->
        entries += PaymentEntry(
            key = "h-${fact.id}",
            kind = PaymentKind.PAID,
            date = fact.chargedAt,
            amount = fact.amount,
            currency = fact.currency,
            cardLast4 = last4(fact.cardId)
        )
    }

    transactions
        .filter { it.type == TransactionType.CREDIT && it.status == TransactionStatus.COMPLETED }
        .forEach { refund ->
            entries += PaymentEntry(
                key = "t-${refund.id}",
                kind = PaymentKind.REFUND,
                date = refund.date,
                amount = refund.amount,
                currency = refund.currency,
                cardLast4 = last4(refund.cardId)
            )
        }

    return entries.sortedWith(
        compareByDescending<PaymentEntry> { it.date }.thenBy { it.kind.ordinal }
    )
}

private fun scheduleSlots(
    subscription: SubscriptionDTO,
    earliestFact: LocalDate?,
    upper: LocalDate
): List<LocalDate> {
    if (earliestFact == null) return listOf(upper)

    val anchor = subscription.next_expected_date
    val cadence = subscription.cadence
    val lower = earliestFact.minusDays(OVERDUE_GRACE_DAYS)
    val slots = sortedSetOf<LocalDate>()

    var back = 0L
    while (back < MAX_SLOTS) {
        val date = anchor.plusCadence(cadence, -back)
        if (date.isBefore(lower)) break
        slots += date
        back++
    }

    var forward = 1L
    while (forward < MAX_SLOTS) {
        val date = anchor.plusCadence(cadence, forward)
        if (date.isAfter(upper)) break
        slots += date
        forward++
    }

    slots += upper
    return slots.toList()
}