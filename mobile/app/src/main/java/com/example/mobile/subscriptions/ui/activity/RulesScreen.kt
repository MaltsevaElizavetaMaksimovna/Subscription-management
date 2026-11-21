package com.example.mobile.subscriptions.ui.activity

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.CalendarMonth
import androidx.compose.material.icons.filled.EventRepeat
import androidx.compose.material.icons.filled.Payments
import androidx.compose.material.icons.filled.ViewWeek
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.unit.dp
import com.example.mobile.subscriptions.R
import com.example.mobile.subscriptions.ui.components.Rules.RuleRow
import com.example.mobile.subscriptions.ui.components.Rules.ThresholdCard
import com.example.mobile.subscriptions.ui.components.ScreenTopBar
import com.example.mobile.subscriptions.ui.components.SectionTitle

private const val CURRENT_THRESHOLD = 1

@Composable
fun RulesScreen(
    modifier: Modifier = Modifier,
    onBackClick: () -> Unit = {}
) {
    Column(modifier = modifier.fillMaxSize()) {
        ScreenTopBar(
            title = stringResource(R.string.rules_title),
            onBackClick = onBackClick
        )

        Column(
            modifier = Modifier
                .fillMaxSize()
                .verticalScroll(rememberScrollState())
                .padding(horizontal = 16.dp, vertical = 8.dp),
            verticalArrangement = Arrangement.spacedBy(16.dp)
        ) {
            ThresholdCard(selectedIndex = CURRENT_THRESHOLD)

            Column(verticalArrangement = Arrangement.spacedBy(8.dp)) {
                SectionTitle(text = stringResource(R.string.rules_section_matching))

                RuleRow(
                    icon = Icons.Filled.ViewWeek,
                    text = stringResource(R.string.rules_week)
                )
                RuleRow(
                    icon = Icons.Filled.CalendarMonth,
                    text = stringResource(R.string.rules_month)
                )
                RuleRow(
                    icon = Icons.Filled.EventRepeat,
                    text = stringResource(R.string.rules_year)
                )
                RuleRow(
                    icon = Icons.Filled.Payments,
                    text = stringResource(R.string.rules_amount)
                )
            }

            Text(
                text = stringResource(R.string.rules_min_repeats),
                modifier = Modifier.padding(start = 4.dp),
                style = MaterialTheme.typography.bodySmall,
                color = MaterialTheme.colorScheme.onSurfaceVariant
            )
        }
    }
}
