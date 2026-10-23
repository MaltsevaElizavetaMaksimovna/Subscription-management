package com.example.mobile.subscriptions.domain.model

import java.time.LocalDate

data class Users(
    val id: String,
    val email: String,
    val display_name: String,
    val avatar_url: String,
    val avatar_url_at: LocalDate,
    val created_at: LocalDate,
    var updated_at: LocalDate
)
