package com.example.mobile.subscriptions.ui.components.SubscriptionDetails

import androidx.compose.foundation.BorderStroke
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.filled.TrendingUp
import androidx.compose.material.icons.filled.Error
import androidx.compose.material.icons.filled.HourglassTop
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
import androidx.compose.ui.tooling.preview.Preview
import androidx.compose.ui.unit.dp
import com.example.mobile.subscriptions.R
import com.example.mobile.subscriptions.domain.model.SubscriptionAlert
import com.example.mobile.subscriptions.ui.theme.SubscriptionsTheme
import com.example.mobile.subscriptions.ui.util.relativeDaysText
import com.example.mobile.subscriptions.ui.util.shortDateText
import com.example.mobile.subscriptions.util.formatMoney
import java.time.LocalDate

@Composable
fun SubscriptionAlertBar(
    alerts: List<SubscriptionAlert>,
    modifier: Modifier = Modifier
) {
    if (alerts.isEmpty()) return

    Column(
        modifier = modifier.fillMaxWidth(),
        verticalArrangement = Arrangement.spacedBy(8.dp)
    ) {
        alerts.forEach { alert -> AlertRow(alert) }
    }
}

@Composable
private fun AlertRow(alert: SubscriptionAlert) {
    val style = alertStyle(alert)

    Surface(
        modifier = Modifier.fillMaxWidth(),
        shape = RoundedCornerShape(16.dp),
        color = style.color.copy(alpha = 0.12f),
        border = BorderStroke(width = 1.dp, color = style.color.copy(alpha = 0.4f))
    ) {
        Row(
            modifier = Modifier.padding(horizontal = 14.dp, vertical = 12.dp),
            verticalAlignment = Alignment.CenterVertically,
            horizontalArrangement = Arrangement.spacedBy(10.dp)
        ) {
            Icon(
                imageVector = style.icon,
                contentDescription = null,
                tint = style.color,
                modifier = Modifier.size(20.dp)
            )

            Text(
                text = alertText(alert),
                style = MaterialTheme.typography.bodyMedium,
                color = style.color
            )
        }
    }
}

private data class AlertStyle(
    val color: Color,
    val icon: ImageVector
)

@Composable
private fun alertStyle(alert: SubscriptionAlert): AlertStyle {
    val scheme = MaterialTheme.colorScheme
    return when (alert) {
        is SubscriptionAlert.PriceIncreased ->
            AlertStyle(scheme.error, Icons.AutoMirrored.Filled.TrendingUp)

        is SubscriptionAlert.PaymentMissed ->
            AlertStyle(scheme.error, Icons.Filled.Error)

        is SubscriptionAlert.TrialEnding ->
            AlertStyle(scheme.primary, Icons.Filled.HourglassTop)
    }
}

@Composable
private fun alertText(alert: SubscriptionAlert): String = when (alert) {
    is SubscriptionAlert.PriceIncreased -> stringResource(
        R.string.alert_price_increased,
        formatMoney(alert.previous, alert.currency),
        formatMoney(alert.current, alert.currency),
        formatMoney(alert.delta, alert.currency),
        alert.percent
    )

    is SubscriptionAlert.PaymentMissed -> stringResource(
        R.string.alert_payment_missed,
        shortDateText(alert.expectedDate)
    )

    is SubscriptionAlert.TrialEnding -> stringResource(
        R.string.alert_trial_until,
        shortDateText(alert.until),
        relativeDaysText(alert.daysLeft)
    )
}

@Preview(showBackground = true, backgroundColor = 0xFF0B0B0C)
@Composable
private fun PreviewAlertBarAll() {
    SubscriptionsTheme {
        SubscriptionAlertBar(
            alerts = listOf(
                SubscriptionAlert.PaymentMissed(LocalDate.of(2026, 8, 12)),
                SubscriptionAlert.PriceIncreased(previous = 799.0, current = 919.0, currency = "RUB"),
                SubscriptionAlert.TrialEnding(until = LocalDate.of(2026, 10, 9), daysLeft = 2)
            ),
            modifier = Modifier.padding(16.dp)
        )
    }
}

@Preview(showBackground = true, backgroundColor = 0xFF0B0B0C)
@Composable
private fun PreviewAlertBarTrialToday() {
    SubscriptionsTheme {
        SubscriptionAlertBar(
            alerts = listOf(
                SubscriptionAlert.TrialEnding(until = LocalDate.of(2026, 10, 7), daysLeft = 0)
            ),
            modifier = Modifier.padding(16.dp)
        )
    }
}