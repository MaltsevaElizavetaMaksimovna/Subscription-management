@file:Suppress("PropertyName")

package com.example.mobile.subscriptions.domain.model

import java.time.Instant

data class Merchants(
    val id: String,
    val name: String,
    val created_at: Instant
)