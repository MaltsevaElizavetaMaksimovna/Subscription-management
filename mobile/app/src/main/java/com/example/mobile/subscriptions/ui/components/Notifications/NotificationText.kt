package com.example.mobile.subscriptions.ui.components.Notifications

import androidx.compose.runtime.Composable
import androidx.compose.ui.res.stringArrayResource
import androidx.compose.ui.res.stringResource
import com.example.mobile.subscriptions.R
import com.example.mobile.subscriptions.domain.model.Cadence
import com.example.mobile.subscriptions.domain.model.Notification
import com.example.mobile.subscriptions.domain.model.NotificationType
import com.example.mobile.subscriptions.domain.model.createdDate
import com.example.mobile.subscriptions.ui.util.relativeDaysText
import com.example.mobile.subscriptions.ui.util.shortDateText
import com.example.mobile.subscriptions.util.formatMoney
import java.time.temporal.ChronoUnit
import androidx.annotation.StringRes

data class NotificationTexts(
    val title: String,
    val body: String
)

@Composable
fun notificationTexts(n: Notification): NotificationTexts {
    if (n.fromPush) {
        return NotificationTexts(
            title = n.pushTitle ?: stringResource(fallbackTitleRes(n.type)),
            body = n.pushBody ?: stringResource(fallbackBodyRes(n.type))
        )
    }

    fun money(value: Double?): String = value?.let { formatMoney(it, n.currency) }.orEmpty()

    val period = periodText(n.cadence)
    val eventDate = n.eventDate?.let { shortDateText(it) }.orEmpty()

    return when (n.type) {
        NotificationType.NEW_FINDING -> NotificationTexts(
            title = stringResource(R.string.notif_finding_title, n.title),
            body = stringResource(
                R.string.notif_finding_body,
                money(n.amount),
                period,
                n.cadence.approxDays()
            )
        )

        NotificationType.UPCOMING_CHARGE -> {
            val days = n.eventDate?.let { ChronoUnit.DAYS.between(n.createdDate, it) } ?: 0L
            val relative = relativeDaysText(days).replaceFirstChar { it.uppercase() }
            NotificationTexts(
                title = stringResource(R.string.notif_upcoming_title, relative, money(n.amount)),
                body = stringResource(R.string.notif_upcoming_body, n.title, eventDate)
            )
        }

        NotificationType.TRIAL_ENDING -> NotificationTexts(
            title = stringResource(R.string.notif_trial_title, n.title, eventDate),
            body = stringResource(R.string.notif_trial_body, money(n.amount))
        )

        NotificationType.PRICE_INCREASED -> {
            val delta = (n.amount ?: 0.0) - (n.previousAmount ?: 0.0)
            NotificationTexts(
                title = stringResource(
                    R.string.notif_price_title,
                    n.title,
                    money(n.previousAmount),
                    money(n.amount)
                ),
                body = stringResource(R.string.notif_price_body, money(delta), period).trim()
            )
        }

        NotificationType.MISSED_CHARGE -> {
            val date = n.eventDate
            NotificationTexts(
                title = stringResource(R.string.notif_missed_title, n.title),
                body = if (n.cadence == Cadence.MONTHLY && date != null) {
                    val month = stringArrayResource(R.array.months_full_nominative)[date.monthValue - 1]
                    stringResource(R.string.notif_missed_body_month, month)
                } else {
                    stringResource(R.string.notif_missed_body_date, eventDate)
                }
            )
        }

        NotificationType.REFUND -> NotificationTexts(
            title = stringResource(R.string.notif_refund_title, money(n.amount), n.title),
            body = n.cardLast4
                ?.let { stringResource(R.string.notif_refund_body_card, it) }
                ?: stringResource(R.string.notif_refund_body)
        )
    }
}

@Composable
private fun periodText(cadence: Cadence?): String = when (cadence) {
    Cadence.WEEKLY -> stringResource(R.string.notif_per_week)
    Cadence.MONTHLY -> stringResource(R.string.notif_per_month)
    Cadence.YEARLY -> stringResource(R.string.notif_per_year)
    null -> ""
}

private fun Cadence?.approxDays(): Int = when (this) {
    Cadence.WEEKLY -> 7
    Cadence.MONTHLY -> 30
    Cadence.YEARLY -> 365
    null -> 0
}

@StringRes
private fun fallbackTitleRes(type: NotificationType): Int = when (type) {
    NotificationType.PRICE_INCREASED -> R.string.notif_settings_price_title
    NotificationType.TRIAL_ENDING -> R.string.notif_settings_trial_title
    NotificationType.MISSED_CHARGE -> R.string.notif_settings_missed_title
    NotificationType.UPCOMING_CHARGE -> R.string.notif_settings_upcoming_title
    NotificationType.NEW_FINDING -> R.string.notif_settings_finding_title
    NotificationType.REFUND -> R.string.push_default_title
}

@StringRes
private fun fallbackBodyRes(type: NotificationType): Int = when (type) {
    NotificationType.PRICE_INCREASED -> R.string.push_fallback_price_increase
    NotificationType.TRIAL_ENDING -> R.string.push_fallback_trial_ending
    NotificationType.MISSED_CHARGE -> R.string.push_fallback_missed_charge
    NotificationType.UPCOMING_CHARGE -> R.string.push_fallback_upcoming_charge
    NotificationType.NEW_FINDING -> R.string.push_fallback_new_finding
    NotificationType.REFUND -> R.string.push_fallback_unknown
}