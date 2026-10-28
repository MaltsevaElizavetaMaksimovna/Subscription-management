@file:Suppress("PropertyName")

package com.example.mobile.subscriptions.data.remote.dto

data class MonthHistoryDto(
    val month: String,
    val items: List<MonthHistoryItemDto>,
    val summary: List<MonthSummaryDto>
)

data class MonthHistoryItemDto(
    val id: String? = null,
    val subscription_id: String,
    val title: String,
    val merchant_icon: String? = null,
    val kind: String,
    val date: String,
    val amount: Double,
    val currency: String,
    val card_id: String? = null,
    val card_last4: String = ""
)

data class MonthSummaryDto(
    val currency: String,
    val spent: Double,
    val upcoming: Double,
    val overdue: Double
)