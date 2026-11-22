package com.example.mobile.subscriptions.ui.components.Notifications

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.unit.dp
import com.example.mobile.subscriptions.R
import com.example.mobile.subscriptions.ui.util.fullDateText
import com.example.mobile.subscriptions.ui.util.pluralsText
import java.time.LocalDate

@Composable
fun NotificationGroupHeader(
    date: LocalDate,
    today: LocalDate,
    unreadCount: Int,
    modifier: Modifier = Modifier
) {
    Row(
        modifier = modifier
            .fillMaxWidth()
            .padding(top = 8.dp, bottom = 2.dp),
        horizontalArrangement = Arrangement.SpaceBetween,
        verticalAlignment = Alignment.CenterVertically
    ) {
        Text(
            text = dayLabel(date, today),
            style = MaterialTheme.typography.labelMedium,
            color = MaterialTheme.colorScheme.onSurfaceVariant
        )

        if (unreadCount > 0) {
            Text(
                text = pluralsText(R.plurals.notifications_new_count, unreadCount, unreadCount),
                style = MaterialTheme.typography.labelMedium,
                color = MaterialTheme.colorScheme.primary
            )
        }
    }
}

@Composable
private fun dayLabel(date: LocalDate, today: LocalDate): String = when {
    date == today -> stringResource(R.string.relative_today)
    date == today.minusDays(1) -> stringResource(R.string.relative_yesterday)
    date.year != today.year -> "${fullDateText(date)} ${date.year}"
    else -> fullDateText(date)
}.uppercase()