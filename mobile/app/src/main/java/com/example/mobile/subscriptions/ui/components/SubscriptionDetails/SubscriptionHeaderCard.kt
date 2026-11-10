package com.example.mobile.subscriptions.ui.components.SubscriptionDetails

import androidx.annotation.StringRes
import androidx.compose.foundation.BorderStroke
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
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
import androidx.compose.material3.Icon
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Surface
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.layout.ContentScale
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.tooling.preview.Preview
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.dp
import coil.compose.SubcomposeAsyncImage
import com.example.mobile.subscriptions.R
import com.example.mobile.subscriptions.domain.model.Cadence
import com.example.mobile.subscriptions.domain.model.SubscriptionDTO
import com.example.mobile.subscriptions.domain.model.SubscriptionStatus
import com.example.mobile.subscriptions.ui.theme.SubscriptionsTheme
import com.example.mobile.subscriptions.util.formatMoney
import com.example.mobile.subscriptions.util.merchantInitials
import java.time.LocalDate

@Composable
fun SubscriptionHeaderCard(
    subscription: SubscriptionDTO,
    modifier: Modifier = Modifier
) {
    Card(
        modifier = modifier.fillMaxWidth(),
        shape = RoundedCornerShape(16.dp),
        colors = CardDefaults.cardColors(
            containerColor = MaterialTheme.colorScheme.surface
        )
    ) {
        Row(
            modifier = Modifier
                .fillMaxWidth()
                .padding(16.dp),
            verticalAlignment = Alignment.CenterVertically,
            horizontalArrangement = Arrangement.spacedBy(14.dp)
        ) {
            MerchantAvatar(
                name = subscription.merchant_name,
                iconUrl = subscription.merchant_icon
            )

            Column(
                modifier = Modifier.weight(1f),
                verticalArrangement = Arrangement.spacedBy(4.dp)
            ) {
                Row(
                    modifier = Modifier.fillMaxWidth(),
                    verticalAlignment = Alignment.CenterVertically,
                    horizontalArrangement = Arrangement.spacedBy(8.dp)
                ) {
                    Text(
                        text = subscription.merchant_name,
                        modifier = Modifier.weight(1f),
                        maxLines = 1,
                        overflow = TextOverflow.Ellipsis,
                        style = MaterialTheme.typography.titleMedium,
                        fontWeight = FontWeight.SemiBold,
                        color = MaterialTheme.colorScheme.onSurface
                    )

                    StatusBadge(badgeStyle(subscription))
                }

                Row(modifier = Modifier.fillMaxWidth()) {
                    Text(
                        text = formatMoney(subscription.amount, subscription.currency),
                        modifier = Modifier.alignByBaseline(),
                        maxLines = 1,
                        style = MaterialTheme.typography.titleLarge,
                        fontWeight = FontWeight.Bold,
                        color = MaterialTheme.colorScheme.onSurface
                    )
                    Text(
                        text = "· ${cadenceAndCardText(subscription)}",
                        modifier = Modifier
                            .weight(1f, fill = false)
                            .padding(start = 8.dp)
                            .alignByBaseline(),
                        maxLines = 1,
                        overflow = TextOverflow.Ellipsis,
                        style = MaterialTheme.typography.bodySmall,
                        color = MaterialTheme.colorScheme.onSurfaceVariant
                    )
                }
            }
        }
    }
}

@Composable
private fun cadenceAndCardText(subscription: SubscriptionDTO): String {
    val cadenceText = stringResource(cadenceRes(subscription.cadence))
    val last4 = subscription.cardLast4.takeIf { it.isNotBlank() } ?: return cadenceText
    return stringResource(R.string.card_cadence_with_card, cadenceText, last4)
}

@Composable
fun MerchantAvatar(
    name: String,
    modifier: Modifier = Modifier,
    iconUrl: String? = null,
    size: Dp = 48.dp
) {
    Surface(
        modifier = modifier.size(size),
        shape = CircleShape,
        color = MaterialTheme.colorScheme.secondary
    ) {
        if (iconUrl.isNullOrBlank()) {
            AvatarInitials(name)
        } else {
            SubcomposeAsyncImage(
                model = iconUrl,
                contentDescription = null,
                modifier = Modifier.fillMaxSize(),
                contentScale = ContentScale.Crop,
                loading = { AvatarInitials(name) },
                error = { AvatarInitials(name) }
            )
        }
    }
}

@Composable
private fun AvatarInitials(name: String) {
    Box(
        modifier = Modifier.fillMaxSize(),
        contentAlignment = Alignment.Center
    ) {
        Text(
            text = merchantInitials(name),
            style = MaterialTheme.typography.titleMedium,
            fontWeight = FontWeight.Bold,
            color = MaterialTheme.colorScheme.onSurface
        )
    }
}

@StringRes
private fun cadenceRes(cadence: Cadence): Int = when (cadence) {
    Cadence.WEEKLY -> R.string.cadence_weekly
    Cadence.MONTHLY -> R.string.cadence_monthly
    Cadence.YEARLY -> R.string.cadence_annual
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
private fun badgeStyle(subscription: SubscriptionDTO): BadgeStyle =
    if (subscription.isPriceIncreased) {
        BadgeStyle(
            MaterialTheme.colorScheme.error,
            R.string.status_price_increased,
            Icons.AutoMirrored.Filled.TrendingUp
        )
    } else {
        statusBadgeStyle(subscription.status)
    }

@Composable
private fun StatusBadge(style: BadgeStyle) {
    Surface(
        color = style.color.copy(alpha = 0.12f),
        shape = CircleShape,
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
                maxLines = 1,
                color = style.color,
                style = MaterialTheme.typography.labelMedium,
                fontWeight = FontWeight.Medium
            )
        }
    }
}

@Preview(showBackground = true, backgroundColor = 0xFF0B0B0C)
@Composable
private fun PreviewHeaderPaid() {
    SubscriptionsTheme {
        SubscriptionHeaderCard(
            subscription = previewSubscription(
                status = SubscriptionStatus.PAID,
                name = "ОблакоБокс",
                amount = 750.0
            ),
            modifier = Modifier.padding(16.dp)
        )
    }
}

@Preview(showBackground = true, backgroundColor = 0xFF0B0B0C)
@Composable
private fun PreviewHeaderPriceIncreased() {
    SubscriptionsTheme {
        SubscriptionHeaderCard(
            subscription = previewSubscription(
                status = SubscriptionStatus.UPCOMING,
                name = "КиноМир",
                amount = 919.0,
                previousAmount = 799.0
            ),
            modifier = Modifier.padding(16.dp)
        )
    }
}

@Preview(showBackground = true, backgroundColor = 0xFF0B0B0C)
@Composable
private fun PreviewHeaderTrialLongName() {
    SubscriptionsTheme {
        SubscriptionHeaderCard(
            subscription = previewSubscription(
                status = SubscriptionStatus.TRIAL,
                name = "Очень длинное название подписки",
                amount = 12990.0
            ),
            modifier = Modifier.padding(16.dp)
        )
    }
}

private fun previewSubscription(
    status: SubscriptionStatus,
    name: String = "Яндекс Плюс",
    amount: Double = 399.0,
    previousAmount: Double? = null
) = SubscriptionDTO(
    id = "preview",
    user_id = "u1",
    merchant_name = name,
    status = status,
    amount = amount,
    previous_amount = previousAmount,
    cadence = Cadence.MONTHLY,
    confidence_score = 0.98,
    next_expected_date = LocalDate.of(2026, 10, 7),
    first_seen_date = LocalDate.of(2024, 5, 7),
    last_seen_date = LocalDate.of(2026, 9, 7),
    card_id = "4417",
    explanation = "Preview"
)