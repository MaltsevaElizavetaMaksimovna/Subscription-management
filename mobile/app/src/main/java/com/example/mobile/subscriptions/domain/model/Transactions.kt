package com.example.mobile.subscriptions.domain.model

import java.time.LocalDate

data class Transactions(
    val id: String,
    val user_id: String,
    val card_id: String,
    val merchant_id: String,
    val merchant_name: String?,
    val amount: String,
    val currency: String,
    val transaction_date: LocalDate,
    val transaction_type: TransactionType,
    val status: TransactionStatus,
    val category: String?,
    val is_synthetic: Boolean,
    val created_at: LocalDate
)

enum class TransactionType {
    DEBIT,
    CREDIT
}

enum class TransactionStatus {
    COMPLETED,
    FAILED
}