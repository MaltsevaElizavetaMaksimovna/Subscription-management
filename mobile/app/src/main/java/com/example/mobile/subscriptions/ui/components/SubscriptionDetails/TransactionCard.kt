package com.example.mobile.subscriptions.ui.components.SubscriptionDetails

import androidx.annotation.StringRes
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.Check
import androidx.compose.material.icons.filled.Error
import androidx.compose.material.icons.filled.Replay
import androidx.compose.material.icons.filled.Timer
import androidx.compose.material3.Icon
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.tooling.preview.Preview
import androidx.compose.ui.unit.dp
import com.example.mobile.subscriptions.R
import com.example.mobile.subscriptions.domain.model.PaymentEntry
import com.example.mobile.subscriptions.domain.model.PaymentKind
import com.example.mobile.subscriptions.ui.theme.SubscriptionsTheme
import com.example.mobile.subscriptions.ui.util.fullDateText
import com.example.mobile.subscriptions.util.formatMoney
import java.time.LocalDate

@Composable
fun TransactionCard(
    entry: PaymentEntry,
    showYear: Boolean,
    modifier: Modifier = Modifier
) {
    val style = paymentStyle(entry.kind)
    val dateText = fullDateText(entry.date).let { if (showYear) "$it ${entry.date.year}" else it }

    Row(
        modifier = modifier
            .fillMaxWidth()
            .padding(vertical = 12.dp),
        verticalAlignment = Alignment.CenterVertically
    ) {
        Column(modifier = Modifier.weight(1f)) {
            Text(
                text = dateText,
                style = MaterialTheme.typography.bodyLarge,
                fontWeight = FontWeight.Medium,
                color = MaterialTheme.colorScheme.onSurface
            )

            if (entry.cardLast4.isNotBlank()) {
                Text(
                    text = "•• ${entry.cardLast4}",
                    style = MaterialTheme.typography.bodySmall,
                    color = MaterialTheme.colorScheme.onSurfaceVariant
                )
            }
        }

        Column(horizontalAlignment = Alignment.End) {
            Text(
                text = amountText(entry),
                style = MaterialTheme.typography.bodyLarge,
                fontWeight = FontWeight.Bold,
                color = style.amountColor
            )

            Row(verticalAlignment = Alignment.CenterVertically) {
                Icon(
                    imageVector = style.icon,
                    contentDescription = null,
                    tint = style.statusColor,
                    modifier = Modifier.size(14.dp)
                )
                Spacer(modifier = Modifier.width(4.dp))
                Text(
                    text = stringResource(style.labelRes),
                    style = MaterialTheme.typography.labelMedium,
                    color = style.statusColor
                )
            }
        }
    }
}

private data class PaymentStyle(
    val amountColor: Color,
    val statusColor: Color,
    val icon: ImageVector,
    @StringRes val labelRes: Int
)

@Composable
private fun paymentStyle(kind: PaymentKind): PaymentStyle {
    val scheme = MaterialTheme.colorScheme
    return when (kind) {
        PaymentKind.UPCOMING ->
            PaymentStyle(scheme.onSurface, scheme.onSurfaceVariant, Icons.Filled.Timer, R.string.status_upcoming)

        PaymentKind.WAITING ->
            PaymentStyle(scheme.onSurface, scheme.onSurfaceVariant, Icons.Filled.Timer, R.string.payment_waiting)

        PaymentKind.PAID ->
            PaymentStyle(scheme.onSurface, scheme.tertiary, Icons.Filled.Check, R.string.status_paid)

        PaymentKind.MISSED ->
            PaymentStyle(scheme.error, scheme.error, Icons.Filled.Error, R.string.status_skipped)

        PaymentKind.REFUND ->
            PaymentStyle(scheme.tertiary, scheme.tertiary, Icons.Filled.Replay, R.string.payment_refund)
    }
}

@Composable
private fun amountText(entry: PaymentEntry): String = when (entry.kind) {
    PaymentKind.MISSED -> stringResource(R.string.payment_not_received)
    PaymentKind.REFUND -> "+" + formatMoney(entry.amount ?: 0.0, entry.currency)
    else -> formatMoney(entry.amount ?: 0.0, entry.currency)
}

@Preview(showBackground = true, backgroundColor = 0xFF0B0B0C)
@Composable
private fun PreviewTransactionCards() {
    fun entry(kind: PaymentKind, day: Int, amount: Double?) = PaymentEntry(
        key = "$kind-$day",
        kind = kind,
        date = LocalDate.of(2026, 10, day),
        amount = amount,
        currency = "RUB",
        cardLast4 = "4417"
    )

    SubscriptionsTheme {
        Column(modifier = Modifier.padding(16.dp)) {
            TransactionCard(entry(PaymentKind.UPCOMING, 12, 919.0), showYear = false)
            TransactionCard(entry(PaymentKind.WAITING, 10, 919.0), showYear = false)
            TransactionCard(entry(PaymentKind.PAID, 8, 919.0), showYear = false)
            TransactionCard(entry(PaymentKind.MISSED, 6, null), showYear = false)
            TransactionCard(entry(PaymentKind.REFUND, 4, 799.0), showYear = true)
        }
    }
}