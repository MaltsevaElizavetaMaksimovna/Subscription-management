@file:Suppress("PropertyName")

package com.example.mobile.subscriptions.domain.model

import java.time.Instant

data class AmountHistory(
    val id: String,
    val subscription_id: String,
    val transaction_id: String?,
    val card_id: String?,
    val amount: String,
    val currency: String,
    val charged_at: Instant,
    val source: AmountSource,
    val created_at: Instant
)

enum class AmountSource {
    DETECTED,
    MANUAL,
    CORRECTED,
    UNKNOWN
}