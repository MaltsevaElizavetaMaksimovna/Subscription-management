package com.example.mobile.subscriptions.ui.components.SubscriptionForm

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.selection.selectableGroup
import androidx.compose.runtime.Composable
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.tooling.preview.Preview
import androidx.compose.ui.unit.dp
import com.example.mobile.subscriptions.R
import com.example.mobile.subscriptions.domain.model.BankCard
import com.example.mobile.subscriptions.ui.components.MySubscriptions.SortOptionCard
import com.example.mobile.subscriptions.ui.theme.SubscriptionsTheme

@Composable
fun CardSelector(
    cards: List<BankCard>,
    selectedId: String?,
    onSelected: (String) -> Unit,
    modifier: Modifier = Modifier
) {
    Column(
        modifier = modifier
            .fillMaxWidth()
            .selectableGroup(),
        verticalArrangement = Arrangement.spacedBy(8.dp)
    ) {
        cards.forEach { card ->
            SortOptionCard(
                label = stringResource(R.string.form_card_label, card.last4),
                selected = card.id == selectedId,
                onClick = { onSelected(card.id) }
            )
        }
    }
}

@Preview(showBackground = true, backgroundColor = 0xFF0B0B0C)
@Composable
private fun PreviewCardSelector() {
    SubscriptionsTheme {
        CardSelector(
            cards = listOf(BankCard("c1", "9082"), BankCard("c2", "4417")),
            selectedId = "c1",
            onSelected = {},
            modifier = Modifier.padding(16.dp)
        )
    }
}
