@file:Suppress("PropertyName")

package com.example.mobile.subscriptions.data.remote.dto

/** GET /history?month=YYYY-MM (раздел «Предстоит реализовать»). Только подписки в состоянии active. */
data class MonthHistoryDto(
    val month: String,
    val items: List<MonthHistoryItemDto>,
    val summary: List<MonthSummaryDto>
)

/**
 * kind: charged — совершённое списание (id — запись истории); overdue — ожидаемое, но не поступившее (id = null).
 * «Предстоит» сервер не отдаёт: клиент берёт будущие даты из next_expected_date подписки.
 */
data class MonthHistoryItemDto(
    val id: String? = null,
    val subscription_id: String,
    val title: String,
    val merchant_icon: String? = null,
    val kind: String, // charged / overdue
    val date: String, // YYYY-MM-DD
    val amount: Double,
    val currency: String,
    val card_id: String? = null,
    val card_last4: String = "" // пустая строка, если карты нет
)

/** Суммы по валютам. Для прошлых месяцев upcoming = 0. */
data class MonthSummaryDto(
    val currency: String,
    val spent: Double,
    val upcoming: Double,
    val overdue: Double
)