@file:Suppress("PropertyName")

package com.example.mobile.subscriptions.data.remote.dto

import kotlinx.serialization.Serializable

@Serializable
data class TransactionDto(
    val id: String,
    val card_id: String,
    val merchant_name: String,
    val amount: Double,
    val currency: String,
    val transaction_date: String,
    val transaction_type: String,
    val status: String,
    val category: String? = null,
    val is_synthetic: Boolean,
    val created_at: String
)