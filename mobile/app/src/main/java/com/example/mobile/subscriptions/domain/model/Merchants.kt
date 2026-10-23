package com.example.mobile.subscriptions.domain.model

import java.time.LocalDate

data class Merchants(
    val id: String,
    val name: String,
    val created_at: LocalDate
)