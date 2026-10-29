package com.example.mobile.subscriptions.domain.model

import java.time.LocalDate

data class HistoryItem(
    val id: String,
    val subscriptionId: String,
    val transactionId: String? = null,
    val cardId: String? = null,
    val amount: Double,
    val currency: String,
    val chargedAt: LocalDate,
    val source: HistorySource
)

enum class HistorySource {
    DETECTED,
    MANUAL,
    CORRECTED
}