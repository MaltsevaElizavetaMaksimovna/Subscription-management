package com.example.mobile.subscriptions.data.remote.mapper

import com.example.mobile.subscriptions.data.remote.dto.CadenceDto
import com.example.mobile.subscriptions.data.remote.dto.NotificationDto
import com.example.mobile.subscriptions.data.remote.dto.NotificationTypeDto
import com.example.mobile.subscriptions.data.remote.dto.notificationType
import com.example.mobile.subscriptions.data.remote.dto.toInstant
import com.example.mobile.subscriptions.data.remote.dto.toLocalDate
import com.example.mobile.subscriptions.domain.model.DEFAULT_CURRENCY
import com.example.mobile.subscriptions.domain.model.Notification
import com.example.mobile.subscriptions.domain.model.NotificationType


fun NotificationDto.toDomainOrNull(): Notification? {
    val kind = when (notificationType) {
        NotificationTypeDto.NEW_FINDING -> NotificationType.NEW_FINDING
        NotificationTypeDto.UPCOMING_CHARGE -> NotificationType.UPCOMING_CHARGE
        NotificationTypeDto.TRIAL_ENDING -> NotificationType.TRIAL_ENDING
        NotificationTypeDto.PRICE_INCREASED -> NotificationType.PRICE_INCREASED
        NotificationTypeDto.MISSED_CHARGE -> NotificationType.MISSED_CHARGE
        NotificationTypeDto.REFUND -> NotificationType.REFUND
        NotificationTypeDto.UNKNOWN -> return null
    }

    val period = CadenceDto.from(cadence)
        .takeIf { it != CadenceDto.UNKNOWN }
        ?.toUi()

    val hasRequiredFields = when (kind) {
        NotificationType.NEW_FINDING -> amount != null && period != null
        NotificationType.UPCOMING_CHARGE,
        NotificationType.TRIAL_ENDING -> amount != null && event_date != null

        NotificationType.PRICE_INCREASED -> amount != null && previous_amount != null
        NotificationType.MISSED_CHARGE -> event_date != null
        NotificationType.REFUND -> amount != null
    }
    if (!hasRequiredFields) return null

    return Notification(
        id = id,
        subscriptionId = subscription_id,
        type = kind,
        title = title.orEmpty(),
        amount = amount,
        previousAmount = previous_amount,
        currency = currency ?: DEFAULT_CURRENCY,
        cadence = period,
        eventDate = event_date?.toLocalDate(),
        cardLast4 = card_last4?.takeIf { it.isNotBlank() },
        createdAt = created_at.toInstant(),
        isRead = is_read
    )
}