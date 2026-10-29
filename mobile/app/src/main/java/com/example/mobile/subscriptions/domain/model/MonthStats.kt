package com.example.mobile.subscriptions.domain.model

import java.time.LocalDate
import java.time.YearMonth
import java.time.temporal.ChronoUnit
import kotlin.math.abs

const val OVERDUE_GRACE_DAYS = 3L

enum class MonthGroup { PAID, UPCOMING, OVERDUE }

data class MonthEntry(
    val subscription: SubscriptionDTO,
    val group: MonthGroup,
    val charged: List<MonthCharge>,
    val overdue: List<MonthCharge>,
    val upcomingDates: List<LocalDate>,
    val expectedAmount: Double
)

data class MonthStats(
    val entries: List<MonthEntry>,
    val totalPaid: Double,
    val totalUpcoming: Double,
    val totalOverdue: Double,
    val paidCount: Int,
    val upcomingCount: Int,
    val overdueCount: Int,
    val hasOtherCurrencies: Boolean
) {
    val totalCount: Int get() = entries.size
}

fun isChargedAround(date: LocalDate, chargedDates: Iterable<LocalDate>): Boolean =
    chargedDates.any { abs(ChronoUnit.DAYS.between(it, date)) <= OVERDUE_GRACE_DAYS }

fun SubscriptionDTO.upcomingDatesIn(
    month: YearMonth,
    today: LocalDate,
    charged: List<MonthCharge>
): List<LocalDate> {
    val chargedDates = charged.map { it.date }
    return chargeDatesIn(month).filter { date ->
        !date.isBefore(today.minusDays(OVERDUE_GRACE_DAYS)) && !isChargedAround(date, chargedDates)
    }
}

fun buildMonthStats(
    month: YearMonth,
    today: LocalDate,
    subscriptions: List<SubscriptionDTO>,
    history: MonthHistory,
    currency: String = DEFAULT_CURRENCY
): MonthStats {
    val factsBySubscription = history.items.groupBy { it.subscriptionId }

    val entries = subscriptions
        .filter { it.status.isInMainLists }
        .mapNotNull { sub ->
            val facts = factsBySubscription[sub.id].orEmpty().sortedBy { it.date }
            val charged = facts.filter { it.kind == ChargeKind.CHARGED }
            val overdue = facts.filter { it.kind == ChargeKind.OVERDUE }
            val upcoming = sub.upcomingDatesIn(month, today, charged)

            val group = when {
                overdue.isNotEmpty() -> MonthGroup.OVERDUE
                upcoming.isNotEmpty() -> MonthGroup.UPCOMING
                charged.isNotEmpty() -> MonthGroup.PAID
                else -> return@mapNotNull null
            }

            val status = when {
                group == MonthGroup.OVERDUE -> SubscriptionStatus.SKIPPED
                sub.isTrial -> SubscriptionStatus.TRIAL
                group == MonthGroup.UPCOMING -> SubscriptionStatus.UPCOMING
                else -> SubscriptionStatus.PAID
            }
            val shownAmount =
                charged.lastOrNull { it.currency == sub.currency }?.amount ?: sub.amount

            MonthEntry(
                subscription = sub.copy(status = status, amount = shownAmount),
                group = group,
                charged = charged,
                overdue = overdue,
                upcomingDates = upcoming,
                expectedAmount = sub.amount
            )
        }

    val totalPaid = entries.flatMap { it.charged }
        .filter { it.currency == currency }
        .map { it.amount }
        .sumMoney()
    val totalOverdue = entries.flatMap { it.overdue }
        .filter { it.currency == currency }
        .map { it.amount }
        .sumMoney()
    val totalUpcoming = entries
        .filter { it.subscription.currency == currency }
        .flatMap { entry -> List(entry.upcomingDates.size) { entry.expectedAmount } }
        .sumMoney()

    val hasOtherCurrencies = entries.any { entry ->
        entry.subscription.currency != currency ||
                (entry.charged + entry.overdue).any { it.currency != currency }
    }

    return MonthStats(
        entries = entries,
        totalPaid = totalPaid,
        totalUpcoming = totalUpcoming,
        totalOverdue = totalOverdue,
        paidCount = entries.count { it.group == MonthGroup.PAID },
        upcomingCount = entries.count { it.group == MonthGroup.UPCOMING },
        overdueCount = entries.count { it.group == MonthGroup.OVERDUE },
        hasOtherCurrencies = hasOtherCurrencies
    )
}