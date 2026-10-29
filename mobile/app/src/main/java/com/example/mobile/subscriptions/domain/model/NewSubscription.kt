package com.example.mobile.subscriptions.domain.model

import java.time.LocalDate

data class NewSubscription(
    val merchantName: String,
    val title: String? = null,
    val amount: Double,
    val cadence: Cadence,
    val nextExpectedDate: LocalDate,
    val cardId: String,
    val currency: String = DEFAULT_CURRENCY,
    val firstSeenDate: LocalDate? = null,
    val lastSeenDate: LocalDate? = null,
    val isTrial: Boolean = false,
    val explanation: String? = null
)