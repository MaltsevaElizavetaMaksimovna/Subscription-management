package com.example.mobile.subscriptions.ui.components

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
import androidx.compose.material.icons.filled.Warning
import androidx.compose.material3.Card
import androidx.compose.material3.Icon
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Surface
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.vector.ImageVector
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
            .padding(horizontal = 14.dp, vertical = 14.dp)
            .clickable { onClick() },
        shape = RoundedCornerShape(16.dp)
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
                        shape = RoundedCornerShape(12.dp),
                        color = MaterialTheme.colorScheme.surfaceVariant
                    ) {
                        Box(contentAlignment = Alignment.Center) {
                            Text(
                                text = subscription.merchant_name.first().toString(),
                                style = MaterialTheme.typography.titleMedium,
                                fontWeight = FontWeight.Bold,
                                color = MaterialTheme.colorScheme.primary
                            )
                        }
                    }
                    Spacer(modifier = Modifier.width(12.dp))

                    Text(
                        text = subscription.merchant_name,
                        style = MaterialTheme.typography.titleMedium,
                        fontWeight = FontWeight.SemiBold
                    )
                }

                Text(
                    text = "${subscription.amount.toInt()} ${subscription.currency}",
                    style = MaterialTheme.typography.titleLarge,
                    fontWeight = FontWeight.Bold,
                    color = MaterialTheme.colorScheme.primary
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
                    color = MaterialTheme.colorScheme.onSurfaceVariant
                )
            }

            Spacer(modifier = Modifier.height(8.dp))

            Row(
                modifier = Modifier.fillMaxWidth(),
                horizontalArrangement = Arrangement.SpaceBetween,
                verticalAlignment = Alignment.CenterVertically
            ) {
                Text(
                    text = "Следующее списание: ${subscription.next_expected_date.dayOfMonth} ${subscription.next_expected_date.month}",
                    style = MaterialTheme.typography.bodySmall,
                    color = MaterialTheme.colorScheme.onSurfaceVariant
                )
            }
        }
    }
}

private fun formatCadence(cadence: Cadence): String {
    return when (cadence) {
        Cadence.WEEKLY -> "Еженедельно"
        Cadence.MONTHLY -> "Ежемесячно"
        Cadence.ANNUAL -> "Ежегодно"
    }
}

@Composable
private fun StatusBadge(status: SubscriptionStatus) {
    val (color, text, icon) = when (status) {
        SubscriptionStatus.PAID -> Triple(Color(0xFF22A06B), "Оплачено", Icons.Default.CheckCircle)
        SubscriptionStatus.UPCOMING -> Triple(Color(0xFF757575), "Впереди", Icons.Default.Warning)
        SubscriptionStatus.TRIAL -> Triple(Color(0xFFFFB300), "Триал", Icons.Default.Warning)
        SubscriptionStatus.REJECTED -> Triple(Color(0xFFD32F2F), "Отклонено", Icons.Default.Warning)
        SubscriptionStatus.HIDDEN -> Triple(Color.Gray, "Скрыто", Icons.Default.Warning)
        SubscriptionStatus.SKIPPED -> Triple(Color(0xFFD32F2F), "Пропущено", Icons.Default.Warning)
    }

    Surface(
        color = color.copy(alpha = 0.12f),
        shape = RoundedCornerShape(8.dp)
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