package com.example.mobile.subscriptions.ui.components.Notifications

import androidx.compose.foundation.BorderStroke
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.filled.ArrowForward
import androidx.compose.material.icons.automirrored.filled.TrendingUp
import androidx.compose.material.icons.filled.Error
import androidx.compose.material.icons.filled.HourglassTop
import androidx.compose.material.icons.filled.Replay
import androidx.compose.material.icons.filled.Schedule
import androidx.compose.material.icons.filled.Search
import androidx.compose.material3.Card
import androidx.compose.material3.CardDefaults
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.Icon
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Surface
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.remember
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import com.example.mobile.subscriptions.R
import com.example.mobile.subscriptions.domain.model.Notification
import com.example.mobile.subscriptions.domain.model.NotificationType
import com.example.mobile.subscriptions.domain.model.createdDate
import com.example.mobile.subscriptions.ui.util.shortDateText
import java.time.Instant
import java.time.ZoneId
import java.time.format.DateTimeFormatter

@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun NotificationCard(
    notification: Notification,
    showTime: Boolean,
    onClick: () -> Unit,
    modifier: Modifier = Modifier
) {
    val scheme = MaterialTheme.colorScheme
    val style = notificationStyle(notification.type)
    val texts = notificationTexts(notification)
    val timeLabel = if (showTime) {
        timeText(notification.createdAt)
    } else {
        shortDateText(notification.createdDate)
    }

    Card(
        onClick = onClick,
        modifier = modifier.fillMaxWidth(),
        shape = RoundedCornerShape(16.dp),
        colors = CardDefaults.cardColors(containerColor = scheme.surface)
    ) {
        Row(
            modifier = Modifier
                .fillMaxWidth()
                .padding(14.dp),
            horizontalArrangement = Arrangement.spacedBy(12.dp)
        ) {
            Box(
                modifier = Modifier
                    .size(40.dp)
                    .clip(RoundedCornerShape(12.dp))
                    .background(style.color.copy(alpha = 0.14f)),
                contentAlignment = Alignment.Center
            ) {
                Icon(
                    imageVector = style.icon,
                    contentDescription = null,
                    tint = style.color,
                    modifier = Modifier.size(20.dp)
                )
            }

            Column(
                modifier = Modifier.weight(1f),
                verticalArrangement = Arrangement.spacedBy(4.dp)
            ) {
                Text(
                    text = texts.title,
                    style = MaterialTheme.typography.titleSmall,
                    fontWeight = FontWeight.SemiBold,
                    color = scheme.onSurface
                )

                Text(
                    text = texts.body,
                    style = MaterialTheme.typography.bodySmall,
                    color = style.bodyColor
                )

                if (notification.type == NotificationType.NEW_FINDING) {
                    FindingAction(modifier = Modifier.padding(top = 4.dp))
                }
            }

            Row(
                verticalAlignment = Alignment.CenterVertically,
                horizontalArrangement = Arrangement.spacedBy(6.dp)
            ) {
                Text(
                    text = timeLabel,
                    maxLines = 1,
                    style = MaterialTheme.typography.labelSmall,
                    color = scheme.onSurfaceVariant
                )

                if (!notification.isRead) {
                    Box(
                        modifier = Modifier
                            .size(8.dp)
                            .clip(CircleShape)
                            .background(scheme.primary)
                    )
                }
            }
        }
    }
}

@Composable
private fun FindingAction(modifier: Modifier = Modifier) {
    val color = MaterialTheme.colorScheme.primary

    Surface(
        modifier = modifier,
        color = color.copy(alpha = 0.12f),
        shape = CircleShape,
        border = BorderStroke(width = 1.dp, color = color.copy(alpha = 0.4f))
    ) {
        Row(
            modifier = Modifier.padding(horizontal = 10.dp, vertical = 4.dp),
            verticalAlignment = Alignment.CenterVertically
        ) {
            Text(
                text = stringResource(R.string.notif_finding_action),
                style = MaterialTheme.typography.labelMedium,
                fontWeight = FontWeight.Medium,
                color = color
            )
            Spacer(modifier = Modifier.width(4.dp))
            Icon(
                imageVector = Icons.AutoMirrored.Filled.ArrowForward,
                contentDescription = null,
                tint = color,
                modifier = Modifier.size(14.dp)
            )
        }
    }
}

private data class NotificationStyle(
    val color: Color,
    val bodyColor: Color,
    val icon: ImageVector
)

@Composable
private fun notificationStyle(type: NotificationType): NotificationStyle {
    val scheme = MaterialTheme.colorScheme
    val neutral = scheme.onSurfaceVariant

    return when (type) {
        NotificationType.NEW_FINDING -> NotificationStyle(scheme.primary, neutral, Icons.Filled.Search)
        NotificationType.UPCOMING_CHARGE -> NotificationStyle(neutral, neutral, Icons.Filled.Schedule)
        NotificationType.TRIAL_ENDING -> NotificationStyle(scheme.primary, neutral, Icons.Filled.HourglassTop)
        NotificationType.PRICE_INCREASED ->
            NotificationStyle(scheme.error, scheme.error, Icons.AutoMirrored.Filled.TrendingUp)

        NotificationType.MISSED_CHARGE -> NotificationStyle(scheme.error, neutral, Icons.Filled.Error)
        NotificationType.REFUND -> NotificationStyle(scheme.tertiary, scheme.tertiary, Icons.Filled.Replay)
    }
}

@Composable
private fun timeText(instant: Instant): String = remember(instant) {
    DateTimeFormatter.ofPattern("HH:mm")
        .withZone(ZoneId.systemDefault())
        .format(instant)
}