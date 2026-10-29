package com.example.mobile.subscriptions.ui.activity

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.IntrinsicSize
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxHeight
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.Add
import androidx.compose.material3.Button
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.FloatingActionButton
import androidx.compose.material3.Icon
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.stringArrayResource
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import com.example.mobile.subscriptions.R
import com.example.mobile.subscriptions.ui.components.SubscriptionScreen.FiltersBottomSheet
import com.example.mobile.subscriptions.ui.components.SubscriptionScreen.MonthSelector
import com.example.mobile.subscriptions.ui.components.SubscriptionScreen.NewFindingsCard
import com.example.mobile.subscriptions.ui.components.SubscriptionScreen.SummaryCard
import com.example.mobile.subscriptions.ui.components.SubscriptionScreen.SwipeableSubscriptionCard
import com.example.mobile.subscriptions.ui.components.SubscriptionScreen.TopSearchBar
import com.example.mobile.subscriptions.ui.util.pluralsText
import com.example.mobile.subscriptions.util.formatMoney
import com.example.mobile.subscriptions.ui.viewmodel.MainUiState
import com.example.mobile.subscriptions.ui.viewmodel.MainViewModel
import org.koin.androidx.compose.koinViewModel

@Composable
fun SubscriptionsScreen(
    modifier: Modifier = Modifier,
    onCardClick: (subscriptionId: String) -> Unit = {},
    onEditClick: (subscriptionId: String) -> Unit = {},
    onNotificationClick: () -> Unit = {},
    onProfileClick: () -> Unit = {},
    onAddNewClick: () -> Unit = {},
    onNewFindingsClick: () -> Unit = {},
    viewModel: MainViewModel = koinViewModel()
) {
    val uiState by viewModel.uiState.collectAsStateWithLifecycle()
    val searchQuery by viewModel.searchQuery.collectAsStateWithLifecycle()
    val selectedMonth by viewModel.selectedMonth.collectAsStateWithLifecycle()
    val filters by viewModel.filters.collectAsStateWithLifecycle()

    val monthLabels = stringArrayResource(R.array.month_chips)

    var showFilters by rememberSaveable { mutableStateOf(false) }
    var revealedId by rememberSaveable { mutableStateOf<String?>(null) }

    LaunchedEffect(Unit) {
        viewModel.loadSubscriptions()
        revealedId = null
    }

    Box(modifier = modifier.fillMaxSize()) {
        Column(modifier = Modifier.fillMaxSize()) {
            TopSearchBar(
                searchQuery = searchQuery,
                onSearchQueryChanged = viewModel::onSearchQueryChanged,
                isFilterActive = filters.activeCount > 0,
                onFilterClick = { showFilters = true },
                onNotificationsClick = onNotificationClick,
                onProfileClick = onProfileClick
            )

            MonthSelector(
                months = monthLabels.asList(),
                selectedMonth = monthLabels[selectedMonth.monthValue - 1],
                onMonthSelected = { label ->
                    viewModel.onMonthSelected(monthLabels.indexOf(label) + 1)
                }
            )

            when (val state = uiState) {
                is MainUiState.Loading -> CenteredContent {
                    CircularProgressIndicator()
                }

                is MainUiState.Error -> CenteredContent {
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

                is MainUiState.Success -> SubscriptionsList(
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

    val successState = uiState as? MainUiState.Success
    if (showFilters && successState != null) {
        FiltersBottomSheet(
            initialFilters = filters,
            candidates = successState.filterCandidates,
            onApply = viewModel::onFiltersApplied,
            onDismiss = { showFilters = false }
        )
    }
}

@Composable
private fun SubscriptionsList(
    state: MainUiState.Success,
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

        item(key = "summary") {
            Row(
                modifier = Modifier
                    .fillMaxWidth()
                    .height(IntrinsicSize.Min),
                horizontalArrangement = Arrangement.spacedBy(12.dp)
            ) {
                SummaryCard(
                    modifier = Modifier
                        .weight(1f)
                        .fillMaxHeight(),
                    title = stringResource(R.string.summary_paid),
                    amount = state.totalPaid,
                    subtitle = stringResource(
                        R.string.summary_paid_subtitle,
                        formatMoney(state.forecastTotal),
                        pluralsText(
                            R.plurals.subscriptions_of_total,
                            state.totalCount,
                            state.paidCount,
                            state.totalCount
                        )
                    ),
                    progress = state.paidProgress
                )

                SummaryCard(
                    modifier = Modifier
                        .weight(1f)
                        .fillMaxHeight(),
                    title = stringResource(R.string.summary_upcoming),
                    amount = state.totalUpcoming,
                    subtitle = pluralsText(
                        R.plurals.subscriptions_count,
                        state.upcomingCount,
                        state.upcomingCount
                    )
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

                // Список отсортирован по дате списания; переключателя сортировки пока нет
                Text(
                    text = stringResource(R.string.list_sort_by_date),
                    style = MaterialTheme.typography.bodySmall,
                    color = MaterialTheme.colorScheme.onSurfaceVariant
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
                onEdit = { onEdit(subscription.id) },
                onHide = { onHide(subscription.id) },
                onReject = { onReject(subscription.id) },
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