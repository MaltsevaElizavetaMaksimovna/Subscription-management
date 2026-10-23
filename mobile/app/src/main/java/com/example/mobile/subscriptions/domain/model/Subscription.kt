@file:Suppress("PropertyName")

package com.example.mobile.subscriptions.domain.model

import java.time.Instant

data class SubscriptionsDTO(
    val id: String,
    val user_id: String,
    val card_id: String?,
    val merchant_id: String,
    val merchant_name: String?,
    val status: SubscriptionStatusDTO,
    val confidence_score: String,
    val cadence: CadenceDTO,
    val typical_amount: String,
    val next_expected_date: Instant,
    val first_seen_date: Instant,
    var last_seen_date: Instant,
    val explanation: Map<String, Any?> = emptyMap(),
    val amount_history: List<AmountHistory> = emptyList(),
    val created_at: Instant,
    var updated_at: Instant
)

enum class SubscriptionStatusDTO {
    ACTIVE,
    TRIAL,
    PENDING,
    HIDDEN,
    REJECTED,
    UNKNOWN
}

enum class CadenceDTO {
    WEEKLY,
    MONTHLY,
    YEARLY,
    UNKNOWN
}