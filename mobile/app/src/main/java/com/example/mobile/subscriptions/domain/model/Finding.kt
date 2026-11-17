package com.example.mobile.subscriptions.domain.model

import java.time.LocalDate
import java.time.temporal.ChronoUnit
import kotlin.math.roundToInt

const val CONFIDENCE_SEGMENTS = 5

private const val MEDIUM_CONFIDENCE = 0.5
private const val HIGH_CONFIDENCE = 0.8
private const val MAX_RECENT_PAYMENTS = 12

enum class ConfidenceLevel {
    LOW,
    MEDIUM,
    HIGH
}

enum class RejectReason {
    UTILITY,
    RENT,
    TRANSFER,
    ONE_TIME,
    OTHER
}

data class FindingPayment(
    val date: LocalDate,
    val amount: Double,
    val currency: String
)

data class FindingDetails(
    val subscription: SubscriptionDTO,
    val explanation: String?,
    val confidence: ConfidenceLevel,
    val confidenceSegments: Int,
    val paymentsCount: Int,
    val minIntervalDays: Int?,
    val maxIntervalDays: Int?,
    val recentPayments: List<FindingPayment>
)

fun confidenceLevel(score: Double): ConfidenceLevel = when {
    score >= HIGH_CONFIDENCE -> ConfidenceLevel.HIGH
    score >= MEDIUM_CONFIDENCE -> ConfidenceLevel.MEDIUM
    else -> ConfidenceLevel.LOW
}

fun confidenceSegments(score: Double): Int =
    (score * CONFIDENCE_SEGMENTS).roundToInt().coerceIn(1, CONFIDENCE_SEGMENTS)

fun buildFindingDetails(
    subscription: SubscriptionDTO,
    history: List<HistoryItem>
): FindingDetails {
    val facts = history
        .filter { it.source != HistorySource.CORRECTED }
        .sortedBy { it.chargedAt }

    val intervals = facts.zipWithNext { previous, next ->
        ChronoUnit.DAYS.between(previous.chargedAt, next.chargedAt).toInt()
    }

    return FindingDetails(
        subscription = subscription,
        explanation = subscription.detectionExplanation(),
        confidence = confidenceLevel(subscription.confidence_score),
        confidenceSegments = confidenceSegments(subscription.confidence_score),
        paymentsCount = facts.size,
        minIntervalDays = intervals.minOrNull(),
        maxIntervalDays = intervals.maxOrNull(),
        recentPayments = facts
            .takeLast(MAX_RECENT_PAYMENTS)
            .reversed()
            .map { FindingPayment(date = it.chargedAt, amount = it.amount, currency = it.currency) }
    )
}