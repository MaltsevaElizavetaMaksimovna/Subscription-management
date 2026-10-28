@file:Suppress("PropertyName")

package com.example.mobile.subscriptions.data.remote.dto

/** Операция. Сумма всегда положительная, направление определяет transaction_type. Даты операций — YYYY-MM-DD. */
data class TransactionDto(
    val id: String,
    val card_id: String,
    val merchant_name: String,
    val amount: Double, // приходит как 199.00
    val currency: String,
    val transaction_date: String,
    val transaction_type: String, // DEBIT / CREDIT (возврат)
    val status: String, // COMPLETED / FAILED; учитывать только COMPLETED
    val category: String? = null,
    val is_synthetic: Boolean,
    val created_at: String // RFC 3339
)