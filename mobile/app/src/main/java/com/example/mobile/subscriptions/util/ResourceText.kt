package com.example.mobile.subscriptions.ui.util

import androidx.annotation.PluralsRes
import androidx.compose.runtime.Composable
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.res.stringArrayResource
import androidx.compose.ui.res.stringResource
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

@Composable
fun relativeDaysText(days: Long): String = when {
    days <= 0L -> stringResource(R.string.relative_today)
    days == 1L -> stringResource(R.string.relative_tomorrow)
    else -> pluralsText(R.plurals.relative_days_until, days.toInt(), days.toInt())
}

@Composable
fun fullDateText(date: LocalDate): String {
    val months = stringArrayResource(R.array.months_full_genitive)
    return "${date.dayOfMonth} ${months[date.monthValue - 1]}"
}

@Composable
fun daysAgoText(days: Long): String = when (days) {
    1L -> stringResource(R.string.relative_yesterday)
    else -> pluralsText(R.plurals.relative_days_ago, days.toInt(), days.toInt())
}