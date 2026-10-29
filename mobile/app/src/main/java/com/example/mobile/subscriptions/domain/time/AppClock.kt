package com.example.mobile.subscriptions.domain.time

import java.time.LocalDate
import java.time.ZoneOffset

fun interface AppClock {
    fun today(): LocalDate
}

object UtcClock : AppClock {
    override fun today(): LocalDate =
        LocalDate.now(ZoneOffset.UTC)
}