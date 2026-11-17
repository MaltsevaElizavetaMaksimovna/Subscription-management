package com.example.mobile.subscriptions.ui.components.Findings

import androidx.annotation.StringRes
import androidx.compose.foundation.BorderStroke
import androidx.compose.foundation.background
import androidx.compose.foundation.horizontalScroll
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
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.AutoAwesome
import androidx.compose.material.icons.outlined.Info
import androidx.compose.material3.Card
import androidx.compose.material3.CardDefaults
import androidx.compose.material3.Icon
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Surface
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.res.stringArrayResource
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import com.example.mobile.subscriptions.R
import com.example.mobile.subscriptions.domain.model.CONFIDENCE_SEGMENTS
import com.example.mobile.subscriptions.domain.model.Cadence
import com.example.mobile.subscriptions.domain.model.ConfidenceLevel
import com.example.mobile.subscriptions.domain.model.FindingDetails
import com.example.mobile.subscriptions.domain.model.FindingPayment
import com.example.mobile.subscriptions.domain.model.SubscriptionDTO
import com.example.mobile.subscriptions.ui.components.SubscriptionDetails.MerchantAvatar
import com.example.mobile.subscriptions.ui.util.fullDateText
import com.example.mobile.subscriptions.ui.util.pluralsText
import com.example.mobile.subscriptions.ui.util.shortDateText
import com.example.mobile.subscriptions.util.formatMoney

@Composable
fun FindingCard(
    details: FindingDetails,
    modifier: Modifier = Modifier
) {
    val scheme = MaterialTheme.colorScheme

    Card(
        modifier = modifier.fillMaxWidth(),
        shape = RoundedCornerShape(20.dp),
        colors = CardDefaults.cardColors(containerColor = scheme.surface),
        border = BorderStroke(1.dp, scheme.outlineVariant)
    ) {
        Column(
            modifier = Modifier.padding(16.dp),
            verticalArrangement = Arrangement.spacedBy(12.dp)
        ) {
            FindingTitle(details.subscription)
            FindingAmount(details.subscription)
            FindingConfidence(details)
            FindingExplanation(details)
        }
    }
}

@Composable
private fun FindingTitle(subscription: SubscriptionDTO) {
    Row(
        modifier = Modifier.fillMaxWidth(),
        verticalAlignment = Alignment.Top,
        horizontalArrangement = Arrangement.spacedBy(12.dp)
    ) {
        MerchantAvatar(
            name = subscription.merchant_name,
            iconUrl = subscription.merchant_icon,
            size = 44.dp
        )

        Column(
            modifier = Modifier
                .weight(1f)
                .padding(top = 2.dp),
            verticalArrangement = Arrangement.spacedBy(2.dp)
        ) {
            Text(
                text = subscription.merchant_name,
                maxLines = 1,
                overflow = TextOverflow.Ellipsis,
                style = MaterialTheme.typography.titleMedium,
                fontWeight = FontWeight.SemiBold,
                color = MaterialTheme.colorScheme.onSurface
            )

            Text(
                text = scheduleText(subscription),
                maxLines = 2,
                overflow = TextOverflow.Ellipsis,
                style = MaterialTheme.typography.bodySmall,
                color = MaterialTheme.colorScheme.onSurfaceVariant
            )
        }

        SuggestionBadge()
    }
}

@Composable
private fun scheduleText(subscription: SubscriptionDTO): String {
    val date = subscription.next_expected_date
    return when (subscription.cadence) {
        Cadence.WEEKLY -> stringResource(
            R.string.findings_schedule_weekly,
            stringArrayResource(R.array.weekdays_dative)[date.dayOfWeek.value - 1]
        )

        Cadence.MONTHLY -> stringResource(R.string.findings_schedule_monthly, date.dayOfMonth)

        Cadence.YEARLY -> stringResource(R.string.findings_schedule_yearly, fullDateText(date))
    }
}

@Composable
private fun SuggestionBadge() {
    val tint = MaterialTheme.colorScheme.onSurfaceVariant

    Surface(
        shape = CircleShape,
        color = Color.Transparent,
        border = BorderStroke(1.dp, MaterialTheme.colorScheme.outline)
    ) {
        Row(
            modifier = Modifier.padding(horizontal = 8.dp, vertical = 4.dp),
            verticalAlignment = Alignment.CenterVertically
        ) {
            Icon(
                imageVector = Icons.Outlined.Info,
                contentDescription = null,
                modifier = Modifier.size(14.dp),
                tint = tint
            )
            Spacer(modifier = Modifier.width(4.dp))
            Text(
                text = stringResource(R.string.status_suggested),
                maxLines = 1,
                style = MaterialTheme.typography.labelMedium,
                color = tint
            )
        }
    }
}

@Composable
private fun FindingAmount(subscription: SubscriptionDTO) {
    val scheme = MaterialTheme.colorScheme

    Surface(
        modifier = Modifier.fillMaxWidth(),
        shape = RoundedCornerShape(14.dp),
        color = scheme.secondary
    ) {
        Row(modifier = Modifier.padding(horizontal = 16.dp, vertical = 14.dp)) {
            Text(
                text = stringResource(
                    R.string.findings_amount_approx,
                    formatMoney(subscription.amount, subscription.currency)
                ),
                modifier = Modifier.alignByBaseline(),
                style = MaterialTheme.typography.headlineMedium,
                fontWeight = FontWeight.Bold,
                color = scheme.onSurface
            )

            Text(
                text = stringResource(periodRes(subscription.cadence)),
                modifier = Modifier
                    .padding(start = 6.dp)
                    .alignByBaseline(),
                style = MaterialTheme.typography.bodyMedium,
                color = scheme.onSurfaceVariant
            )
        }
    }
}

@StringRes
private fun periodRes(cadence: Cadence): Int = when (cadence) {
    Cadence.WEEKLY -> R.string.findings_per_week
    Cadence.MONTHLY -> R.string.findings_per_month
    Cadence.YEARLY -> R.string.findings_per_year
}

@Composable
private fun FindingConfidence(details: FindingDetails) {
    val scheme = MaterialTheme.colorScheme

    Surface(
        modifier = Modifier.fillMaxWidth(),
        shape = RoundedCornerShape(14.dp),
        color = scheme.secondary
    ) {
        Column(
            modifier = Modifier.padding(horizontal = 16.dp, vertical = 12.dp),
            verticalArrangement = Arrangement.spacedBy(6.dp)
        ) {
            Row(
                modifier = Modifier.fillMaxWidth(),
                verticalAlignment = Alignment.CenterVertically
            ) {
                Text(
                    text = stringResource(R.string.findings_confidence_label),
                    style = MaterialTheme.typography.bodyMedium,
                    color = scheme.onSurfaceVariant
                )

                Spacer(modifier = Modifier.width(6.dp))

                Text(
                    text = stringResource(confidenceRes(details.confidence)),
                    style = MaterialTheme.typography.bodyMedium,
                    fontWeight = FontWeight.SemiBold,
                    color = scheme.primary
                )

                Spacer(modifier = Modifier.weight(1f))

                ConfidenceMeter(filled = details.confidenceSegments)
            }

            statsText(details)?.let { stats ->
                Text(
                    text = stats,
                    style = MaterialTheme.typography.bodySmall,
                    color = scheme.onSurfaceVariant
                )
            }
        }
    }
}

@StringRes
private fun confidenceRes(level: ConfidenceLevel): Int = when (level) {
    ConfidenceLevel.LOW -> R.string.findings_confidence_low
    ConfidenceLevel.MEDIUM -> R.string.findings_confidence_medium
    ConfidenceLevel.HIGH -> R.string.findings_confidence_high
}

@Composable
private fun ConfidenceMeter(filled: Int) {
    val scheme = MaterialTheme.colorScheme

    Row(horizontalArrangement = Arrangement.spacedBy(4.dp)) {
        repeat(CONFIDENCE_SEGMENTS) { index ->
            Box(
                modifier = Modifier
                    .width(14.dp)
                    .height(4.dp)
                    .clip(CircleShape)
                    .background(if (index < filled) scheme.primary else scheme.outlineVariant)
            )
        }
    }
}
@Composable
private fun statsText(details: FindingDetails): String? {
    if (details.paymentsCount == 0) return null

    val payments = pluralsText(
        R.plurals.findings_payments_count,
        details.paymentsCount,
        details.paymentsCount
    )

    val min = details.minIntervalDays
    val max = details.maxIntervalDays
    if (min == null || max == null) return payments

    val interval = if (min == max) {
        pluralsText(R.plurals.findings_interval_exact, max, max)
    } else {
        pluralsText(R.plurals.findings_interval_range, max, min, max)
    }
    return stringResource(R.string.findings_stats, payments, interval)
}

@Composable
private fun FindingExplanation(details: FindingDetails) {
    if (details.explanation == null && details.recentPayments.isEmpty()) return

    val scheme = MaterialTheme.colorScheme

    Surface(
        modifier = Modifier.fillMaxWidth(),
        shape = RoundedCornerShape(14.dp),
        color = scheme.secondary
    ) {
        Column(
            modifier = Modifier.padding(14.dp),
            verticalArrangement = Arrangement.spacedBy(10.dp)
        ) {
            Row(
                verticalAlignment = Alignment.CenterVertically,
                horizontalArrangement = Arrangement.spacedBy(6.dp)
            ) {
                Icon(
                    imageVector = Icons.Filled.AutoAwesome,
                    contentDescription = null,
                    modifier = Modifier.size(16.dp),
                    tint = scheme.primary
                )
                Text(
                    text = stringResource(R.string.details_explanation_title),
                    style = MaterialTheme.typography.titleSmall,
                    fontWeight = FontWeight.SemiBold,
                    color = scheme.onSurface
                )
            }

            details.explanation?.let { text ->
                Text(
                    text = text,
                    style = MaterialTheme.typography.bodyMedium,
                    color = scheme.onSurfaceVariant
                )
            }

            if (details.recentPayments.isNotEmpty()) {
                Row(
                    modifier = Modifier.horizontalScroll(rememberScrollState()),
                    horizontalArrangement = Arrangement.spacedBy(8.dp)
                ) {
                    details.recentPayments.forEach { payment ->
                        PaymentChip(payment)
                    }
                }
            }
        }
    }
}

@Composable
private fun PaymentChip(payment: FindingPayment) {
    val scheme = MaterialTheme.colorScheme

    Column(
        modifier = Modifier
            .clip(RoundedCornerShape(10.dp))
            .background(scheme.surface)
            .padding(horizontal = 10.dp, vertical = 6.dp),
        horizontalAlignment = Alignment.CenterHorizontally
    ) {
        Text(
            text = formatMoney(payment.amount, payment.currency),
            maxLines = 1,
            style = MaterialTheme.typography.labelLarge,
            fontWeight = FontWeight.SemiBold,
            color = scheme.onSurface
        )

        Text(
            text = shortDateText(payment.date).uppercase(),
            maxLines = 1,
            style = MaterialTheme.typography.labelSmall,
            color = scheme.onSurfaceVariant
        )
    }
}