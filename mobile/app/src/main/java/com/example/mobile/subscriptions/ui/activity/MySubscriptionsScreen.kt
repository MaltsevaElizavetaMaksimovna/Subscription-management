package com.example.mobile.subscriptions.ui.activity

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.material3.Button
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import com.example.mobile.subscriptions.ui.components.MySubscriptions.TopSearchSortBar
import com.example.mobile.subscriptions.ui.viewmodel.MySubscriptionsUiState
import com.example.mobile.subscriptions.ui.viewmodel.MySubscriptionsViewModel
import org.koin.androidx.compose.koinViewModel
import com.example.mobile.subscriptions.R
import com.example.mobile.subscriptions.ui.components.SubscriptionScreen.NewFindingsCard
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.Add
import androidx.compose.material3.FloatingActionButton
import androidx.compose.material3.Icon
import androidx.compose.runtime.LaunchedEffect
import com.example.mobile.subscriptions.ui.components.MySubscriptions.SortBottomSheet
import com.example.mobile.subscriptions.ui.components.SubscriptionScreen.CardMode
import com.example.mobile.subscriptions.ui.components.SubscriptionScreen.SwipeableSubscriptionCard


@Composable
fun MySubscriptionsScreen(
    modifier: Modifier = Modifier,
    onCardClick: (subscriptionId: String) -> Unit = {},
    onEditClick: (subscriptionId: String) -> Unit = {},
    onAddNewClick: () -> Unit = {},
    onNewFindingsClick: () -> Unit = {},
    viewModel: MySubscriptionsViewModel = koinViewModel()
) {
    val uiState by viewModel.uiState.collectAsStateWithLifecycle()
    val searchQuery by viewModel.searchQuery.collectAsStateWithLifecycle()
    val sortOption by viewModel.sortOption.collectAsStateWithLifecycle()

    var showSortList by rememberSaveable { mutableStateOf(false) }
    var revealedId by rememberSaveable { mutableStateOf<String?>(null) }

    LaunchedEffect(Unit) {
        viewModel.loadSubscriptions()
        revealedId = null
    }

    Box(modifier = modifier.fillMaxSize()) {
        Column(
            modifier = Modifier.fillMaxSize()
        ) {
            TopSearchSortBar(
                searchQuery = searchQuery,
                onSearchQueryChanged = viewModel::onSearchQueryChanged,
                onSortClick = { showSortList = true }
            )

            when (val state = uiState) {
                is MySubscriptionsUiState.Loading -> CenteredContent {
                    CircularProgressIndicator()
                }

                is MySubscriptionsUiState.Error -> CenteredContent {
                    Text(
                        text = stringResource(R.string.list_error),
                        style = MaterialTheme.typography.bodyLarge,
                        color = MaterialTheme.colorScheme.onSurface
                    )
                    Spacer(modifier = Modifier.height(12.dp))
                    Button(onClick = viewModel::loadSubscriptions) {
                        Text(stringResource(R.string.action_retry))
                    }
                }

                is MySubscriptionsUiState.Success -> SubscriptionsList(
                    state = state,
                    revealedId = revealedId,
                    onRevealedIdChange = { revealedId = it },
                    onNewFindingsClick = onNewFindingsClick,
                    onCardClick = { id ->
                        onCardClick(id)
                    },
                    onEdit = { id ->
                        revealedId = null
                        onEditClick(id)
                    },
                    onHide = { id ->
                        revealedId = null
                        viewModel.hideSubscription(id)
                    },
                    onReject = { id ->
                        revealedId = null
                        viewModel.rejectSubscription(id)
                    }
                )
            }
        }

        FloatingActionButton(
            onClick = onAddNewClick,
            modifier = Modifier
                .align(Alignment.BottomEnd)
                .padding(16.dp),
            containerColor = MaterialTheme.colorScheme.primary,
            contentColor = MaterialTheme.colorScheme.onPrimary,
            shape = CircleShape
        ) {
            Icon(
                imageVector = Icons.Default.Add,
                contentDescription = stringResource(R.string.cd_add_subscription)
            )
        }
    }

    if (showSortList) {
        SortBottomSheet(
            initialOption = sortOption,
            onApply = viewModel::onSortOptionApplied,
            onDismiss = { showSortList = false }
        )
    }
}

@Composable
private fun SubscriptionsList(
    state: MySubscriptionsUiState.Success,
    revealedId: String?,
    onRevealedIdChange: (String?) -> Unit,
    onNewFindingsClick: () -> Unit,
    onCardClick: (String) -> Unit,
    onEdit: (String) -> Unit,
    onHide: (String) -> Unit,
    onReject: (String) -> Unit
) {
    LazyColumn(
        modifier = Modifier.fillMaxSize(),
        contentPadding = PaddingValues(start = 16.dp, end = 16.dp, top = 8.dp, bottom = 88.dp),
        verticalArrangement = Arrangement.spacedBy(10.dp)
    ) {
        if (state.newFindingsCount > 0) {
            item(key = "new_findings") {
                NewFindingsCard(
                    count = state.newFindingsCount,
                    onClick = onNewFindingsClick,
                    modifier = Modifier.fillMaxWidth()
                )
            }
        }

        item(key = "header") {
            Row(
                modifier = Modifier
                    .fillMaxWidth()
                    .padding(top = 6.dp),
                horizontalArrangement = Arrangement.SpaceBetween,
                verticalAlignment = Alignment.CenterVertically
            ) {
                Text(
                    text = stringResource(R.string.list_title),
                    style = MaterialTheme.typography.titleLarge,
                    fontWeight = FontWeight.Bold,
                    color = MaterialTheme.colorScheme.onBackground
                )

                Text(
                    text = stringResource(R.string.subscriptions_amount, state.subscriptions.size),
                    style = MaterialTheme.typography.bodySmall,
                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                )
            }
        }

        if (state.subscriptions.isEmpty()) {
            item(key = "empty") {
                Text(
                    text = stringResource(R.string.list_empty),
                    style = MaterialTheme.typography.bodyMedium,
                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                    modifier = Modifier.padding(vertical = 24.dp)
                )
            }
        }

        items(state.subscriptions, key = { it.id }) { subscription ->
            SwipeableSubscriptionCard(
                subscription = subscription,
                isRevealed = revealedId == subscription.id,
                onRevealedChange = { revealed ->
                    onRevealedIdChange(
                        when {
                            revealed -> subscription.id
                            revealedId == subscription.id -> null
                            else -> revealedId
                        }
                    )
                },
                onClick = { onCardClick(subscription.id) },
                onEdit = { onEdit(subscription.id)},
                onHide = { onHide(subscription.id)},
                onReject = {onReject(subscription.id)},
                mode = CardMode.CATALOG,
                modifier = Modifier.animateItem()
            )
        }
    }
}

@Composable
private fun CenteredContent(content: @Composable () -> Unit) {
    Column(
        modifier = Modifier.fillMaxSize(),
        horizontalAlignment = Alignment.CenterHorizontally,
        verticalArrangement = Arrangement.Center
    ) {
        content()
    }
}