package com.example.mobile.subscriptions.data.remote.mapper

import com.example.mobile.subscriptions.data.remote.dto.HistoryItemDto
import com.example.mobile.subscriptions.data.remote.dto.HistoryKindDto
import com.example.mobile.subscriptions.data.remote.dto.HistorySourceDto
import com.example.mobile.subscriptions.data.remote.dto.MonthHistoryDto
import com.example.mobile.subscriptions.data.remote.dto.MonthHistoryItemDto
import com.example.mobile.subscriptions.data.remote.dto.kindType
import com.example.mobile.subscriptions.data.remote.dto.sourceType
import com.example.mobile.subscriptions.data.remote.dto.toLocalDate
import com.example.mobile.subscriptions.domain.model.ChargeKind
import com.example.mobile.subscriptions.domain.model.HistoryItem
import com.example.mobile.subscriptions.domain.model.HistorySource
import com.example.mobile.subscriptions.domain.model.MonthCharge
import com.example.mobile.subscriptions.domain.model.MonthHistory
import com.example.mobile.subscriptions.domain.model.MonthSummary
import java.time.YearMonth

fun HistoryItemDto.toDomain(): HistoryItem = HistoryItem(
    id = id,
    subscriptionId = subscription_id,
    transactionId = transaction_id,
    cardId = card_id,
    amount = amount,
    currency = currency,
    chargedAt = charged_at.toLocalDate(),
    source = when (sourceType) {
        HistorySourceDto.MANUAL -> HistorySource.MANUAL
        HistorySourceDto.CORRECTED -> HistorySource.CORRECTED
        HistorySourceDto.DETECTED, HistorySourceDto.UNKNOWN -> HistorySource.DETECTED
    }
)

fun MonthHistoryItemDto.toDomainOrNull(): MonthCharge? {
    val chargeKind = when (kindType) {
        HistoryKindDto.CHARGED -> ChargeKind.CHARGED
        HistoryKindDto.OVERDUE -> ChargeKind.OVERDUE
        HistoryKindDto.UNKNOWN -> return null
    }
    return MonthCharge(
        id = id,
        subscriptionId = subscription_id,
        title = title,
        merchantIcon = merchant_icon,
        kind = chargeKind,
        date = date.toLocalDate(),
        amount = amount,
        currency = currency,
        cardId = card_id,
        cardLast4 = card_last4
    )
}

fun MonthHistoryDto.toDomain(): MonthHistory = MonthHistory(
    month = YearMonth.parse(month),
    items = items.mapNotNull { it.toDomainOrNull() },
    summary = summary.map { MonthSummary(it.currency, it.spent, it.upcoming, it.overdue) }
)
