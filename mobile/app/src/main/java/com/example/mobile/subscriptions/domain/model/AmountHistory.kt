package com.example.mobile.subscriptions.domain.model

import java.time.LocalDate

data class AmountHistory(
    val id: String,
    val subscription_id: String,
    val transaction_id: String,
    val card_id: String,
    val amount: String,
    val currency: String,
    val charged_at: LocalDate,
    val source: AmountSource,
    val created_at: LocalDate
)

enum class AmountSource {
    DETECTED,
    MANUAL,
    CORRECTED
}