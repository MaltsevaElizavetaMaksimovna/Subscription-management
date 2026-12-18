package com.example.mobile.subscriptions.domain.model

import java.time.Instant
import java.time.LocalDate
import java.time.ZoneOffset

enum class NotificationType {
    NEW_FINDING,
    UPCOMING_CHARGE,
    TRIAL_ENDING,
    PRICE_INCREASED,
    MISSED_CHARGE,
    REFUND
}

data class Notification(
    val id: String,
    val subscriptionId: String? = null,
    val type: NotificationType,
    val title: String,
    val amount: Double? = null,
    val previousAmount: Double? = null,
    val currency: String = DEFAULT_CURRENCY,
    val cadence: Cadence? = null,
    val eventDate: LocalDate? = null,
    val cardLast4: String? = null,
    val createdAt: Instant,
    val isRead: Boolean = false,
    val pushTitle: String? = null,
    val pushBody: String? = null,
    val fromPush: Boolean = false
)

val Notification.createdDate: LocalDate
    get() = createdAt.atZone(ZoneOffset.UTC).toLocalDate()

enum class NotificationFilter(private val types: Set<NotificationType>?) {
    ALL(null),
    PRICE(setOf(NotificationType.PRICE_INCREASED)),
    TRIAL(setOf(NotificationType.TRIAL_ENDING)),
    CHARGES(
        setOf(
            NotificationType.UPCOMING_CHARGE,
            NotificationType.MISSED_CHARGE,
            NotificationType.REFUND
        )
    ),
    FINDINGS(setOf(NotificationType.NEW_FINDING));

    fun matches(notification: Notification): Boolean =
        types == null || notification.type in types
}

data class NotificationGroup(
    val date: LocalDate,
    val items: List<Notification>
) {
    val unreadCount: Int get() = items.count { !it.isRead }
}

fun List<Notification>.groupByDay(): List<NotificationGroup> =
    sortedByDescending { it.createdAt }
        .groupBy { it.createdDate }
        .map { (date, items) -> NotificationGroup(date, items) }