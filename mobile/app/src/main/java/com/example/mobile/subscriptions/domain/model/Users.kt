@file:Suppress("PropertyName")

package com.example.mobile.subscriptions.domain.model

import java.time.Instant

data class Users(
    val id: String,
    val email: String,
    val display_name: String?,
    val avatar_url: String?,
    val avatar_updated_at: Instant?,
    val created_at: Instant,
    var updated_at: Instant
)