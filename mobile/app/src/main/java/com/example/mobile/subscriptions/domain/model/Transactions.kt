@file:Suppress("PropertyName")

package com.example.mobile.subscriptions.domain.model

import java.time.Instant

data class Transactions(
    val id: String,
    val user_id: String,
    val card_id: String,
    val merchant_id: String,
    val merchant_name: String?,
    val amount: String,
    val currency: String,
    val transaction_date: Instant,
    val transaction_type: TransactionType,
    val status: TransactionStatus,
    val category: String?,
    val is_synthetic: Boolean,
    val created_at: Instant
)

enum class TransactionType {
    DEBIT,
    CREDIT,
    UNKNOWN
}

enum class TransactionStatus {
    COMPLETED,
    FAILED,
    UNKNOWN
}