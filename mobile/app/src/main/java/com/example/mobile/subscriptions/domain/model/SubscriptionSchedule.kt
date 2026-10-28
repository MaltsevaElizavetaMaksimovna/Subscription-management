package com.example.mobile.subscriptions.domain.model

import java.time.LocalDate
import java.time.YearMonth
import java.time.temporal.ChronoUnit

fun SubscriptionDTO.chargeDatesIn(month: YearMonth): List<LocalDate> {
    val monthEnd = month.atEndOfMonth()

    val dates: List<LocalDate> = when (cadence) {
        Cadence.WEEKLY -> {
            val daysToMonthStart = ChronoUnit.DAYS.between(next_expected_date, month.atDay(1))
            // округление вверх до целых недель: первое списание не раньше начала месяца
            val weeksToFirst = (daysToMonthStart + 6).floorDiv(7L)
            generateSequence(next_expected_date.plusWeeks(weeksToFirst)) { it.plusWeeks(1) }
                .takeWhile { !it.isAfter(monthEnd) }
                .toList()
        }

        Cadence.MONTHLY -> {
            val months = ChronoUnit.MONTHS.between(YearMonth.from(next_expected_date), month)
            listOf(next_expected_date.plusMonths(months))
        }

        Cadence.YEARLY -> {
            val years = (month.year - next_expected_date.year).toLong()
            val date = next_expected_date.plusYears(years)
            if (YearMonth.from(date) == month) listOf(date) else emptyList()
        }
    }

    return dates.filter { !it.isBefore(first_seen_date) }
}