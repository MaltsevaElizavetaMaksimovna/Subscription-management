package com.example.mobile.subscriptions.domain.model

import java.time.LocalDate
import java.time.YearMonth

enum class ChargeKind {
    CHARGED,
    OVERDUE
}

data class MonthCharge(
    val id: String?,
    val subscriptionId: String,
    val title: String,
    val merchantIcon: String? = null,
    val kind: ChargeKind,
    val date: LocalDate,
    val amount: Double,
    val currency: String,
    val cardId: String? = null,
    val cardLast4: String = ""
)

data class MonthSummary(
    val currency: String,
    val spent: Double,
    val upcoming: Double,
    val overdue: Double
)

data class MonthHistory(
    val month: YearMonth,
    val items: List<MonthCharge>,
    val summary: List<MonthSummary> = emptyList()
)