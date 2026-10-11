package com.example.mobile.subscriptions.ui.components

import android.icu.util.Currency
import androidx.compose.foundation.BorderStroke
import androidx.compose.foundation.clickable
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
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.CheckCircle
import androidx.compose.material.icons.filled.Error
import androidx.compose.material.icons.filled.HourglassTop
import androidx.compose.material.icons.filled.Info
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
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.tooling.preview.Preview
import androidx.compose.ui.unit.dp
import com.example.mobile.subscriptions.domain.model.Cadence
import com.example.mobile.subscriptions.domain.model.SubscriptionDTO
import com.example.mobile.subscriptions.domain.model.SubscriptionStatus
import java.time.LocalDate

@Composable
fun SubscriptionCard(
    subscription: SubscriptionDTO,
    onClick: () -> Unit,
) {
    Card(
        modifier = Modifier
            .fillMaxWidth()
            .padding(horizontal = 14.dp, vertical = 5.dp)
            .clickable { onClick() },
        shape = RoundedCornerShape(16.dp),
        colors = CardDefaults.cardColors(
            containerColor = MaterialTheme.colorScheme.surface
        )
    ) {
        Column(modifier = Modifier.padding(14.dp)) {
            Row(
                modifier = Modifier.fillMaxWidth(),
                verticalAlignment = Alignment.CenterVertically,
                horizontalArrangement = Arrangement.SpaceBetween
            ) {
                Row(verticalAlignment = Alignment.CenterVertically) {
                    Surface(
                        modifier = Modifier.size(40.dp),
                        shape = RoundedCornerShape(9999.dp),
                        color = MaterialTheme.colorScheme.secondary
                    ) {
                        Box(contentAlignment = Alignment.Center) {
                            Text(
                                text = subscription.merchant_name.take(2).uppercase(),
                                style = MaterialTheme.typography.titleMedium,
                                fontWeight = FontWeight.Bold,
                                color = MaterialTheme.colorScheme.onSurface
                            )
                        }
                    }
                    Spacer(modifier = Modifier.width(12.dp))

                    Text(
                        text = subscription.merchant_name,
                        style = MaterialTheme.typography.titleMedium,
                        fontWeight = FontWeight.SemiBold,
                        color = MaterialTheme.colorScheme.onSurface
                    )
                }

                Text(
                    text = "${subscription.amount.toInt()} ${formatCurrency(subscription.currency)}",
                    style = MaterialTheme.typography.titleLarge,
                    fontWeight = FontWeight.Bold,
                    color = MaterialTheme.colorScheme.onSurface
                )
            }

            Spacer(modifier = Modifier.height(8.dp))

            Row(
                modifier = Modifier.fillMaxWidth(),
                horizontalArrangement = Arrangement.SpaceBetween,
                verticalAlignment = Alignment.CenterVertically
            ) {
                StatusBadge(status = subscription.status)

                Spacer(modifier = Modifier.weight(1f))

                Text(
                    text = formatCadence(subscription.cadence),
                    style = MaterialTheme.typography.bodySmall,
                    color = MaterialTheme.colorScheme.onSecondary
                )
            }

            Spacer(modifier = Modifier.height(8.dp))

            Row(
                modifier = Modifier.fillMaxWidth(),
                horizontalArrangement = Arrangement.SpaceBetween,
                verticalAlignment = Alignment.CenterVertically
            ) {
                Text(
                    text = "Следующее списание: ${subscription.next_expected_date.dayOfMonth} ${formatNextMonth(subscription.next_expected_date.month.toString())}",
                    style = MaterialTheme.typography.bodySmall,
                    color = MaterialTheme.colorScheme.onSecondary
                )
            }
        }
    }
}

private fun formatCadence(cadence: Cadence): String {
    return when (cadence) {
        Cadence.WEEKLY -> "еженедельно"
        Cadence.MONTHLY -> "ежемесячно"
        Cadence.ANNUAL -> "ежегодно"
    }
}

private fun formatNextMonth(month: String): String {
    return when (month.lowercase()) {
        "january" -> "янв"
        "february" -> "фев"
        "march" -> "мар"
        "may" -> "май"
        "april" -> "апр"
        "june" -> "июнь"
        "july" -> "июль"
        "august" -> "авг"
        "september" -> "сен"
        "october" -> "окт"
        "november" -> "ноя"
        else -> "дек"
    }
}

private fun formatCurrency(currency: String): String {
    return when (currency.uppercase()) {
        "RUB" -> "₽"
        "USD" -> "$"
        "EUR" -> "€"
        "GBP" -> "£"
        "KZT" -> "₸"
        "CNY" -> "¥"
        "TRY" -> "₺"
        "INR" -> "₹"
        else -> currency.uppercase()
    }
}

@Composable
private fun StatusBadge(status: SubscriptionStatus) {
    val (color, text, icon) = when (status) {
        SubscriptionStatus.PAID -> Triple(MaterialTheme.colorScheme.tertiary, "Оплачено", Icons.Filled.CheckCircle)
        SubscriptionStatus.UPCOMING -> Triple(MaterialTheme.colorScheme.onSecondary, "Предстоит", Icons.Filled.Timer)
        SubscriptionStatus.TRIAL -> Triple(MaterialTheme.colorScheme.primary, "Пробный период", Icons.Filled.HourglassTop)
        SubscriptionStatus.REJECTED -> Triple(MaterialTheme.colorScheme.error, "Отклонено", Icons.Default.Warning)
        SubscriptionStatus.HIDDEN -> Triple(MaterialTheme.colorScheme.secondary, "Скрыто", Icons.Filled.RemoveRedEye)
        SubscriptionStatus.SKIPPED -> Triple(MaterialTheme.colorScheme.error, "Пропущено", Icons.Filled.Error)
    }

    Surface(
        color = color.copy(alpha = 0.12f),
        shape = RoundedCornerShape(9999.dp),
        border = BorderStroke(color = color, width = 1.dp)
    ) {
        Row(
            modifier = Modifier.padding(horizontal = 8.dp, vertical = 4.dp),
            verticalAlignment = Alignment.CenterVertically
        ) {
            Icon(
                imageVector = icon,
                contentDescription = null,
                modifier = Modifier.size(16.dp),
                tint = color
            )
            Spacer(modifier = Modifier.width(4.dp))
            Text(
                text = text,
                color = color,
                style = MaterialTheme.typography.labelMedium,
                fontWeight = FontWeight.Medium
            )
        }
    }
}

@Preview(showBackground = true)
@Composable
fun PreviewSubscriptionCardActive() {
    SubscriptionCard(
        subscription = SubscriptionDTO(
            id = "1", user_id = "u1", merchant_name = "Яндекс Плюс",
            status = SubscriptionStatus.PAID, amount = 399.0,
            cadence = Cadence.MONTHLY, confidence_score = 0.98,
            next_expected_date = LocalDate.of(2026, 10, 7),
            first_seen_date = LocalDate.of(2024, 5, 7),
            last_seen_date = LocalDate.of(2026, 9, 7),
            explanation = "NO"
        ),
        onClick = {}
    )
}