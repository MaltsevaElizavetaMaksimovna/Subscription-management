package com.example.mobile.subscriptions.ui.components.SubscriptionScreen

import androidx.annotation.StringRes
import androidx.compose.foundation.BorderStroke
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.filled.TrendingUp
import androidx.compose.material.icons.filled.AutoAwesome
import androidx.compose.material.icons.filled.CheckCircle
import androidx.compose.material.icons.filled.Error
import androidx.compose.material.icons.filled.HourglassTop
import androidx.compose.material.icons.filled.RemoveRedEye
import androidx.compose.material.icons.filled.Timer
import androidx.compose.material.icons.filled.Warning
import androidx.compose.material3.Card
import androidx.compose.material3.CardDefaults
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.Icon
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Surface
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.tooling.preview.Preview
import androidx.compose.ui.unit.dp
import com.example.mobile.subscriptions.R
import com.example.mobile.subscriptions.domain.model.Cadence
import com.example.mobile.subscriptions.domain.model.SubscriptionDTO
import com.example.mobile.subscriptions.domain.model.SubscriptionStatus
import com.example.mobile.subscriptions.ui.theme.SubscriptionsTheme
import com.example.mobile.subscriptions.ui.util.shortDateText
import com.example.mobile.subscriptions.util.formatMoney
import com.example.mobile.subscriptions.util.merchantInitials
import java.time.LocalDate

enum class CardMode {
    SCHEDULE,
    CATALOG
}

@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun SubscriptionCard(
    subscription: SubscriptionDTO,
    onClick: () -> Unit,
    modifier: Modifier = Modifier,
    mode: CardMode = CardMode.SCHEDULE
) {
    Card(
        onClick = onClick,
        modifier = modifier.fillMaxWidth(),
        shape = RoundedCornerShape(16.dp),
        colors = CardDefaults.cardColors(
            containerColor = MaterialTheme.colorScheme.surface
        )
    ) {
        Column(modifier = Modifier.padding(14.dp)) {
            Row(
                modifier = Modifier.fillMaxWidth(),
                verticalAlignment = Alignment.CenterVertically,
                horizontalArrangement = Arrangement.spacedBy(12.dp)
            ) {
                MerchantAvatar(name = subscription.merchant_name)

                Text(
                    text = subscription.merchant_name,
                    modifier = Modifier.weight(1f),
                    maxLines = 1,
                    overflow = TextOverflow.Ellipsis,
                    style = MaterialTheme.typography.titleMedium,
                    fontWeight = FontWeight.SemiBold,
                    color = MaterialTheme.colorScheme.onSurface
                )

                Text(
                    text = formatMoney(subscription.amount, subscription.currency),
                    style = MaterialTheme.typography.titleLarge,
                    fontWeight = FontWeight.Bold,
                    color = MaterialTheme.colorScheme.onSurface
                )
            }

            Spacer(modifier = Modifier.height(8.dp))

            Row(
                modifier = Modifier.fillMaxWidth(),
                verticalAlignment = Alignment.CenterVertically
            ) {
                StatusBadge(badgeStyle(subscription, mode))

                Spacer(modifier = Modifier.weight(1f))

                val cadenceText = stringResource(cadenceRes(subscription.cadence))
                val metaText = subscription.card_last4?.let { last4 ->
                    stringResource(R.string.card_cadence_with_card, cadenceText, last4)
                } ?: cadenceText

                Text(
                    text = metaText,
                    style = MaterialTheme.typography.bodySmall,
                    color = MaterialTheme.colorScheme.onSurfaceVariant
                )
            }

            Spacer(modifier = Modifier.height(8.dp))

            val dateText = shortDateText(subscription.next_expected_date)
            Text(
                text = if (subscription.status == SubscriptionStatus.TRIAL) {
                    stringResource(R.string.card_trial_until, dateText)
                } else {
                    stringResource(R.string.card_next_charge, dateText)
                },
                style = MaterialTheme.typography.bodySmall,
                color = MaterialTheme.colorScheme.onSurfaceVariant
            )
        }
    }
}

@Composable
private fun MerchantAvatar(name: String) {
    Surface(
        modifier = Modifier.size(40.dp),
        shape = CircleShape,
        color = MaterialTheme.colorScheme.secondary
    ) {
        Box(contentAlignment = Alignment.Center) {
            Text(
                text = merchantInitials(name),
                style = MaterialTheme.typography.titleMedium,
                fontWeight = FontWeight.Bold,
                color = MaterialTheme.colorScheme.onSurface
            )
        }
    }
}

@StringRes
private fun cadenceRes(cadence: Cadence): Int = when (cadence) {
    Cadence.WEEKLY -> R.string.cadence_weekly
    Cadence.MONTHLY -> R.string.cadence_monthly
    Cadence.ANNUAL -> R.string.cadence_annual
}

private data class BadgeStyle(
    val color: Color,
    @StringRes val textRes: Int,
    val icon: ImageVector
)

@Composable
private fun statusBadgeStyle(status: SubscriptionStatus): BadgeStyle {
    val scheme = MaterialTheme.colorScheme
    return when (status) {
        SubscriptionStatus.PAID ->
            BadgeStyle(scheme.tertiary, R.string.status_paid, Icons.Filled.CheckCircle)

        SubscriptionStatus.UPCOMING ->
            BadgeStyle(scheme.onSurfaceVariant, R.string.status_upcoming, Icons.Filled.Timer)

        SubscriptionStatus.TRIAL ->
            BadgeStyle(scheme.primary, R.string.status_trial, Icons.Filled.HourglassTop)

        SubscriptionStatus.SUGGESTED ->
            BadgeStyle(scheme.onSurfaceVariant, R.string.status_suggested, Icons.Filled.AutoAwesome)

        SubscriptionStatus.REJECTED ->
            BadgeStyle(scheme.error, R.string.status_rejected, Icons.Filled.Warning)

        SubscriptionStatus.HIDDEN ->
            BadgeStyle(scheme.onSurfaceVariant, R.string.status_hidden, Icons.Filled.RemoveRedEye)

        SubscriptionStatus.SKIPPED ->
            BadgeStyle(scheme.error, R.string.status_skipped, Icons.Filled.Error)
    }
}

@Composable
private fun badgeStyle(subscription: SubscriptionDTO, mode: CardMode): BadgeStyle {
    val scheme = MaterialTheme.colorScheme
    return when (mode) {
        CardMode.SCHEDULE -> when {
            subscription.isPriceIncreased -> BadgeStyle(
                scheme.error, R.string.status_price_increased,
                Icons.AutoMirrored.Filled.TrendingUp
            )

            else -> statusBadgeStyle(subscription.status)
        }

        CardMode.CATALOG -> when {
            subscription.status == SubscriptionStatus.TRIAL -> statusBadgeStyle(SubscriptionStatus.TRIAL)

            subscription.isPriceIncreased -> BadgeStyle(
                scheme.error, R.string.status_price_increased,
                Icons.AutoMirrored.Filled.TrendingUp
            )

            else -> BadgeStyle(scheme.tertiary, R.string.status_active, Icons.Filled.CheckCircle)
        }
    }
}

@Composable
private fun StatusBadge(style: BadgeStyle) {

    Surface(
        color = style.color.copy(alpha = 0.12f),
        shape = CircleShape,
        border = BorderStroke(width = 1.dp, color = style.color)
    ) {
        Row(
            modifier = Modifier.padding(horizontal = 8.dp, vertical = 4.dp),
            verticalAlignment = Alignment.CenterVertically
        ) {
            Icon(
                imageVector = style.icon,
                contentDescription = null,
                modifier = Modifier.size(16.dp),
                tint = style.color
            )
            Spacer(modifier = Modifier.width(4.dp))
            Text(
                text = stringResource(style.textRes),
                color = style.color,
                style = MaterialTheme.typography.labelMedium,
                fontWeight = FontWeight.Medium
            )
        }
    }
}

@Preview(showBackground = true, backgroundColor = 0xFF0B0B0C)
@Composable
private fun PreviewSubscriptionCardPaid() {
    SubscriptionsTheme {
        SubscriptionCard(
            subscription = previewSubscription(SubscriptionStatus.PAID),
            onClick = {},
            modifier = Modifier.padding(16.dp)
        )
    }
}

@Preview(showBackground = true, backgroundColor = 0xFF0B0B0C)
@Composable
private fun PreviewSubscriptionCardTrial() {
    SubscriptionsTheme {
        SubscriptionCard(
            subscription = previewSubscription(SubscriptionStatus.TRIAL),
            onClick = {},
            modifier = Modifier.padding(16.dp)
        )
    }
}

private fun previewSubscription(status: SubscriptionStatus) = SubscriptionDTO(
    id = "preview",
    user_id = "u1",
    merchant_name = "Яндекс Плюс",
    status = status,
    amount = 399.0,
    cadence = Cadence.MONTHLY,
    confidence_score = 0.98,
    next_expected_date = LocalDate.of(2026, 10, 7),
    first_seen_date = LocalDate.of(2024, 5, 7),
    last_seen_date = LocalDate.of(2026, 9, 7),
    card_last4 = "4417",
    explanation = "Preview"
)