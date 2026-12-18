package com.example.mobile.subscriptions.push

data class PushPayload(
    val messageId: String,
    val type: String?,
    val subscriptionId: String?,
    val title: String?,
    val body: String?,
    val sentAtMillis: Long
)