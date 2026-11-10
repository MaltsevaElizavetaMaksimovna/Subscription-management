package com.example.mobile.subscriptions.domain.model

data class BankCard(
    val id: String,
    val last4: String,
    val isActive: Boolean = true
)