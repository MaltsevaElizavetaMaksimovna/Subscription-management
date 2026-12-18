package com.example.mobile.subscriptions.domain.model

data class LinkedCard(
    val card: BankCard,
    val foundSubscriptions: Int?
)