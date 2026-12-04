@file:Suppress("PropertyName")

package com.example.mobile.subscriptions.data.remote.dto

import kotlinx.serialization.Serializable

@Serializable
data class SubscriptionDto(
    val id: String,
    val user_id: String,
    val merchant_name: String,
    val title: String? = null,
    val merchant_icon: String? = null,
    val status: String,
    val state: String,
    val amount: Double,
    val previous_amount: Double? = null,
    val currency: String,
    val cadence: String,
    val confidence_score: Double,
    val next_expected_date: String,
    val first_seen_date: String,
    val last_seen_date: String,
    val card_last4: String,
    val card_id: String? = null,
    val is_trial: Boolean,
    val is_manual: Boolean,
    val explanation: String,
    val previous_state: String? = null,
    val history: List<HistoryItemDto>? = null
)

@Serializable
data class HistoryItemDto(
    val id: String,
    val subscription_id: String,
    val transaction_id: String? = null,
    val card_id: String? = null,
    val amount: Double,
    val currency: String,
    val charged_at: String,
    val source: String
)

@Serializable
data class CreateSubscriptionRequest(
    val merchant_name: String,
    val amount: Double,
    val cadence: String,
    val next_expected_date: String,
    val title: String? = null,
    val previous_amount: Double? = null,
    val currency: String? = null,
    val first_seen_date: String? = null,
    val last_seen_date: String? = null,
    val card_id: String? = null,
    val card_last4: String? = null,
    val is_trial: Boolean? = null,
    val explanation: String? = null,
    val state: String? = null
)

@Serializable
data class UpdateSubscriptionRequest(
    val title: String? = null,
    val amount: Double? = null,
    val cadence: String? = null,
    val next_expected_date: String? = null,
    val card_id: String? = null,
    val is_trial: Boolean? = null,
    val explanation: String? = null
)
