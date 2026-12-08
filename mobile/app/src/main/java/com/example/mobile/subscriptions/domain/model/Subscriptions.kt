package com.example.mobile.subscriptions.domain.model

import java.time.LocalDate

data class SubscriptionDTO(
    val id: String,
    val user_id: String,

    val merchant_name: String,
    val merchant_icon: String? = null,
    val title: String? = null,
    val status: SubscriptionStatus,
    val amount: Double,

    val previous_amount: Double? = null,
    val currency: String = DEFAULT_CURRENCY,
    val cadence: Cadence,
    val confidence_score: Double,
    val next_expected_date: LocalDate,
    val first_seen_date: LocalDate,
    val last_seen_date: LocalDate,

    val card_id: String,
    val isTrial: Boolean = false,
    val explanation: String,

    val isManual: Boolean = false,
    val state: SubscriptionState = SubscriptionState.ACTIVE,
    val previousState: SubscriptionState? = null,
    val cardUuid: String? = null,
    val history: List<HistoryItem>? = null
) {
    val isPriceIncreased: Boolean
        get() {
            val previous = previous_amount ?: return false
            if (amount <= previous) return false
            return history?.let { !hasTwoChargesAtPrice(it, amount, currency) } ?: true
        }

    val cardLast4: String get() = card_id
}

enum class SubscriptionStatus {
    PAID,
    UPCOMING,
    TRIAL,
    SUGGESTED,
    REJECTED,
    HIDDEN,
    SKIPPED,
}

enum class SubscriptionState {
    ACTIVE,
    PENDING,
    HIDDEN,
    REJECTED
}

enum class Cadence {
    WEEKLY,
    MONTHLY,
    YEARLY
}

private val NOT_IN_MAIN_LIST = setOf(
    SubscriptionStatus.HIDDEN,
    SubscriptionStatus.REJECTED,
    SubscriptionStatus.SUGGESTED
)

val SubscriptionStatus.isInMainLists: Boolean
    get() = this !in NOT_IN_MAIN_LIST