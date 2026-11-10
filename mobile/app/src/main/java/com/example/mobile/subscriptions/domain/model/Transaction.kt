package com.example.mobile.subscriptions.domain.model

import java.time.LocalDate

enum class TransactionType {
    DEBIT,
    CREDIT
}

enum class TransactionStatus {
    COMPLETED,
    FAILED
}

data class Transaction(
    val id: String,
    val cardId: String,
    val merchantName: String,
    val amount: Double,
    val currency: String,
    val date: LocalDate,
    val type: TransactionType,
    val status: TransactionStatus
)