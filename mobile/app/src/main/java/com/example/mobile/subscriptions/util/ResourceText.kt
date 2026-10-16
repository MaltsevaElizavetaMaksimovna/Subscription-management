package com.example.mobile.subscriptions.ui.util

import androidx.annotation.PluralsRes
import androidx.compose.runtime.Composable
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.res.stringArrayResource
import com.example.mobile.subscriptions.R
import java.time.LocalDate

@Composable
fun shortDateText(date: LocalDate): String {
    val months = stringArrayResource(R.array.months_short_genitive)
    return "${date.dayOfMonth} ${months[date.monthValue - 1]}"
}

@Composable
fun pluralsText(@PluralsRes id: Int, quantity: Int, vararg formatArgs: Any): String {
    val resources = LocalContext.current.resources
    return resources.getQuantityString(id, quantity, *formatArgs)
}