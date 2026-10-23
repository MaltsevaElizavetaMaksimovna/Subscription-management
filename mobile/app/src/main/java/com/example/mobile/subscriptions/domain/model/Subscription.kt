package com.example.mobile.subscriptions.domain.model

import java.time.LocalDate

data class SubscriptionsDTO(
    val id: String,
    val user_id: String,
    val card_id: String?,
    val merchant_id: String,
    val merchant_name: String?,
    val status: SubscriptionStatus,
    val confidence_score: String,
    val cadence: Cadence,
    val typical_amount: String,
    val next_expected_date: LocalDate,
    val first_seen_date: LocalDate,
    var last_seen_date: LocalDate,
//    val explanation:,
    val created_at: LocalDate,
    var updated_at: LocalDate
)