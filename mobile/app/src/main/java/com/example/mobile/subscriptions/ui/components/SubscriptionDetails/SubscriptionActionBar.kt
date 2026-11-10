package com.example.mobile.subscriptions.ui.components.SubscriptionDetails

import androidx.annotation.StringRes
import androidx.compose.foundation.layout.Arrangement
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
import androidx.compose.material.icons.filled.Block
import androidx.compose.material.icons.filled.Edit
import androidx.compose.material.icons.filled.Visibility
import androidx.compose.material.icons.filled.VisibilityOff
import androidx.compose.material3.Button
import androidx.compose.material3.ButtonDefaults
import androidx.compose.material3.Icon
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.tooling.preview.Preview
import androidx.compose.ui.unit.dp
import com.example.mobile.subscriptions.R
import com.example.mobile.subscriptions.domain.model.DetailsAction
import com.example.mobile.subscriptions.ui.theme.SubscriptionsTheme

@Composable
fun SubscriptionActionsBar(
    actions: List<DetailsAction>,
    enabled: Boolean,
    onEditClick: () -> Unit,
    onHideClick: () -> Unit,
    onUnhideClick: () -> Unit,
    onRejectClick: () -> Unit,
    modifier: Modifier = Modifier
) {
    if (actions.isEmpty()) return

    val mainActions = actions.filter { it != DetailsAction.REJECT }

    Column(
        modifier = modifier
            .fillMaxWidth()
            .padding(top = 6.dp),
        horizontalAlignment = Alignment.CenterHorizontally,
        verticalArrangement = Arrangement.spacedBy(8.dp)
    ) {
        if (mainActions.isNotEmpty()) {
            Row(
                modifier = Modifier.fillMaxWidth(),
                horizontalArrangement = Arrangement.spacedBy(12.dp)
            ) {
                mainActions.forEach { action ->
                    ActionButton(
                        label = stringResource(action.labelRes()),
                        icon = action.icon(),
                        enabled = enabled,
                        onClick = when (action) {
                            DetailsAction.EDIT -> onEditClick
                            DetailsAction.HIDE -> onHideClick
                            DetailsAction.UNHIDE -> onUnhideClick
                            DetailsAction.REJECT -> onRejectClick
                        },
                        modifier = Modifier.weight(1f)
                    )
                }
            }
        }

        if (DetailsAction.REJECT in actions) {
            TextButton(onClick = onRejectClick, enabled = enabled) {
                Icon(
                    imageVector = Icons.Filled.Block,
                    contentDescription = null,
                    modifier = Modifier.size(18.dp)
                )
                Spacer(modifier = Modifier.width(6.dp))
                Text(
                    text = stringResource(R.string.details_action_not_subscription),
                    style = MaterialTheme.typography.bodyMedium
                )
            }
        }
    }
}

@Composable
private fun ActionButton(
    label: String,
    icon: ImageVector,
    enabled: Boolean,
    onClick: () -> Unit,
    modifier: Modifier = Modifier
) {
    val scheme = MaterialTheme.colorScheme

    Button(
        onClick = onClick,
        enabled = enabled,
        modifier = modifier.height(48.dp),
        shape = RoundedCornerShape(16.dp),
        colors = ButtonDefaults.buttonColors(
            containerColor = scheme.secondary,
            contentColor = scheme.onSurface
        )
    ) {
        Icon(
            imageVector = icon,
            contentDescription = null,
            modifier = Modifier.size(18.dp)
        )
        Spacer(modifier = Modifier.width(8.dp))
        Text(
            text = label,
            style = MaterialTheme.typography.labelLarge,
            fontWeight = FontWeight.Medium,
            maxLines = 1
        )
    }
}

@StringRes
private fun DetailsAction.labelRes(): Int = when (this) {
    DetailsAction.EDIT -> R.string.action_edit
    DetailsAction.HIDE -> R.string.action_hide
    DetailsAction.UNHIDE -> R.string.details_action_unhide
    DetailsAction.REJECT -> R.string.details_action_not_subscription
}

private fun DetailsAction.icon(): ImageVector = when (this) {
    DetailsAction.EDIT -> Icons.Filled.Edit
    DetailsAction.HIDE -> Icons.Filled.VisibilityOff
    DetailsAction.UNHIDE -> Icons.Filled.Visibility
    DetailsAction.REJECT -> Icons.Filled.Block
}

@Preview(showBackground = true, backgroundColor = 0xFF0B0B0C)
@Composable
private fun PreviewActionsActive() {
    SubscriptionsTheme {
        SubscriptionActionsBar(
            actions = listOf(DetailsAction.EDIT, DetailsAction.HIDE, DetailsAction.REJECT),
            enabled = true,
            onEditClick = {},
            onHideClick = {},
            onUnhideClick = {},
            onRejectClick = {},
            modifier = Modifier.padding(16.dp)
        )
    }
}

@Preview(showBackground = true, backgroundColor = 0xFF0B0B0C)
@Composable
private fun PreviewActionsHidden() {
    SubscriptionsTheme {
        SubscriptionActionsBar(
            actions = listOf(DetailsAction.UNHIDE, DetailsAction.EDIT),
            enabled = true,
            onEditClick = {},
            onHideClick = {},
            onUnhideClick = {},
            onRejectClick = {},
            modifier = Modifier.padding(16.dp)
        )
    }
}