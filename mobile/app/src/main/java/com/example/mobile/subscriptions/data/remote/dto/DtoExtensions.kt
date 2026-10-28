package com.example.mobile.subscriptions.data.remote.dto

import java.time.Instant
import java.time.LocalDate
import java.time.OffsetDateTime

fun String.toLocalDate(): LocalDate = LocalDate.parse(this)

fun String.toInstant(): Instant = OffsetDateTime.parse(this).toInstant()

val SubscriptionDto.stateType get() = SubscriptionStateDto.from(state)
val SubscriptionDto.statusType get() = SubscriptionStatusDto.from(status)
val SubscriptionDto.cadenceType get() = CadenceDto.from(cadence)
val SubscriptionDto.previousStateType get() = SubscriptionStateDto.from(previous_state)

val SubscriptionDto.displayTitle: String get() = title?.takeIf { it.isNotBlank() } ?: merchant_name

val HistoryItemDto.sourceType get() = HistorySourceDto.from(source)

val CardDto.cardType get() = CardTypeDto.from(card_type)
val CardDto.paymentSystem get() = PaymentSystemDto.from(payment_system)

val CardDto.isLinked: Boolean get() = is_linked ?: true

val TransactionDto.transactionType get() = TransactionTypeDto.from(transaction_type)
val TransactionDto.statusType get() = TransactionStatusDto.from(status)

val MonthHistoryItemDto.kindType get() = HistoryKindDto.from(kind)

val DetectionRunDto.statusType get() = DetectionStatusDto.from(status)