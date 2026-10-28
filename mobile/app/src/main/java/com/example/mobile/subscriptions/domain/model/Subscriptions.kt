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
    val currency: String = "RUB",
    val cadence: Cadence,
    val confidence_score: Double,
    val next_expected_date: LocalDate,
    val first_seen_date: LocalDate,
    val last_seen_date: LocalDate,

    val card_id: String,
    val isTrial: Boolean = false,
    val explanation: String
//    val amount_history:
) {
    val isPriceIncreased: Boolean
        get() = previous_amount != null && amount > previous_amount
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

enum class Cadence {
    WEEKLY,
    MONTHLY,
    YEARLY
}