package com.example.mobile.subscriptions.ui.components.SubscriptionDetails

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.material3.HorizontalDivider
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.tooling.preview.Preview
import androidx.compose.ui.unit.dp
import com.example.mobile.subscriptions.R
import com.example.mobile.subscriptions.domain.model.PaymentEntry
import com.example.mobile.subscriptions.domain.model.PaymentKind
import com.example.mobile.subscriptions.ui.theme.SubscriptionsTheme
import java.time.LocalDate

private const val COLLAPSED_COUNT = 10

@Composable
fun TransactionsHistory(
    entries: List<PaymentEntry>,
    today: LocalDate,
    modifier: Modifier = Modifier,
    isError: Boolean = false,
    onRetry: () -> Unit = {}
) {
    var expanded by rememberSaveable { mutableStateOf(false) }

    Column(modifier = modifier.fillMaxWidth()) {
        Text(
            text = stringResource(R.string.details_history_title),
            style = MaterialTheme.typography.titleSmall,
            fontWeight = FontWeight.SemiBold,
            color = MaterialTheme.colorScheme.onSurface,
            modifier = Modifier.padding(top = 6.dp, bottom = 2.dp)
        )

        when {
            isError -> Column(
                modifier = Modifier.fillMaxWidth().padding(vertical = 12.dp),
                horizontalAlignment = Alignment.CenterHorizontally,
                verticalArrangement = Arrangement.spacedBy(4.dp)
            ) {
                Text(
                    text = stringResource(R.string.details_history_error),
                    style = MaterialTheme.typography.bodyMedium,
                    color = MaterialTheme.colorScheme.onSurfaceVariant
                )
                TextButton(onClick = onRetry) {
                    Text(stringResource(R.string.action_retry))
                }
            }

            entries.isEmpty() -> Text(
                text = stringResource(R.string.details_history_empty),
                style = MaterialTheme.typography.bodyMedium,
                color = MaterialTheme.colorScheme.onSurfaceVariant,
                modifier = Modifier.padding(vertical = 12.dp)
            )

            else -> {
                val visible = if (expanded) entries else entries.take(COLLAPSED_COUNT)

                visible.forEachIndexed { index, entry ->
                    TransactionCard(
                        entry = entry,
                        showYear = entry.date.year != today.year
                    )
                    if (index < visible.lastIndex) {
                        HorizontalDivider(color = MaterialTheme.colorScheme.outlineVariant)
                    }
                }

                if (!expanded && entries.size > COLLAPSED_COUNT) {
                    TextButton(
                        onClick = { expanded = true },
                        modifier = Modifier.align(Alignment.CenterHorizontally)
                    ) {
                        Text(stringResource(R.string.details_history_show_all, entries.size))
                    }
                }
            }
        }
    }
}

@Preview(showBackground = true, backgroundColor = 0xFF0B0B0C)
@Composable
private fun PreviewTransactionsHistory() {
    val today = LocalDate.of(2026, 10, 5)

    fun entry(kind: PaymentKind, date: LocalDate, amount: Double?) = PaymentEntry(
        key = "$kind-$date",
        kind = kind,
        date = date,
        amount = amount,
        currency = "RUB",
        cardLast4 = "4417"
    )

    SubscriptionsTheme {
        TransactionsHistory(
            entries = listOf(
                entry(PaymentKind.UPCOMING, LocalDate.of(2026, 10, 12), 919.0),
                entry(PaymentKind.PAID, LocalDate.of(2026, 9, 12), 919.0),
                entry(PaymentKind.MISSED, LocalDate.of(2026, 8, 12), null),
                entry(PaymentKind.REFUND, LocalDate.of(2026, 7, 14), 799.0),
                entry(PaymentKind.PAID, LocalDate.of(2026, 7, 12), 799.0),
                entry(PaymentKind.PAID, LocalDate.of(2025, 12, 12), 799.0)
            ),
            today = today,
            modifier = Modifier.padding(16.dp)
        )
    }
}

@Preview(showBackground = true, backgroundColor = 0xFF0B0B0C)
@Composable
private fun PreviewTransactionsHistoryError() {
    SubscriptionsTheme {
        TransactionsHistory(
            entries = emptyList(),
            today = LocalDate.of(2026, 10, 5),
            isError = true,
            modifier = Modifier.padding(16.dp)
        )
    }
}