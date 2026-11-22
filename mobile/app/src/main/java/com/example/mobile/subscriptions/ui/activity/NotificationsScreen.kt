package com.example.mobile.subscriptions.ui.activity

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.material3.Button
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Scaffold
import androidx.compose.material3.SnackbarHost
import androidx.compose.material3.SnackbarHostState
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.remember
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.unit.dp
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import com.example.mobile.subscriptions.R
import com.example.mobile.subscriptions.domain.model.Notification
import com.example.mobile.subscriptions.domain.model.NotificationFilter
import com.example.mobile.subscriptions.domain.model.NotificationType
import com.example.mobile.subscriptions.ui.components.Notifications.NotificationCard
import com.example.mobile.subscriptions.ui.components.Notifications.NotificationFilterChips
import com.example.mobile.subscriptions.ui.components.Notifications.NotificationGroupHeader
import com.example.mobile.subscriptions.ui.components.Notifications.TopNotificationsScreenBar
import com.example.mobile.subscriptions.ui.viewmodel.NotificationsUiState
import com.example.mobile.subscriptions.ui.viewmodel.NotificationsViewModel
import org.koin.androidx.compose.koinViewModel
@Composable
fun NotificationsScreen(
    modifier: Modifier = Modifier,
    onBackClick: () -> Unit = {},
    onSubscriptionClick: (subscriptionId: String) -> Unit = {},
    onFindingClick: () -> Unit = {},
    viewModel: NotificationsViewModel = koinViewModel()
) {
    val uiState by viewModel.uiState.collectAsStateWithLifecycle()
    val filter by viewModel.filter.collectAsStateWithLifecycle()
    val snackbarHostState = remember { SnackbarHostState() }

    LaunchedEffect(viewModel) {
        viewModel.events.collect { message -> snackbarHostState.showSnackbar(message) }
    }

    NotificationsContent(
        state = uiState,
        filter = filter,
        snackbarHostState = snackbarHostState,
        onBackClick = onBackClick,
        onFilterSelected = viewModel::onFilterSelected,
        onMarkAllReadClick = viewModel::onMarkAllRead,
        onRetryClick = viewModel::load,
        onNotificationClick = { notification ->
            viewModel.onNotificationOpened(notification.id)
            when {
                notification.type == NotificationType.NEW_FINDING -> onFindingClick()
                notification.subscriptionId != null -> onSubscriptionClick(notification.subscriptionId)
            }
        },
        modifier = modifier
    )
}

@Composable
private fun NotificationsContent(
    state: NotificationsUiState,
    filter: NotificationFilter,
    snackbarHostState: SnackbarHostState,
    onBackClick: () -> Unit,
    onFilterSelected: (NotificationFilter) -> Unit,
    onMarkAllReadClick: () -> Unit,
    onRetryClick: () -> Unit,
    onNotificationClick: (Notification) -> Unit,
    modifier: Modifier = Modifier
) {
    val unreadCount = (state as? NotificationsUiState.Success)?.unreadCount ?: 0

    Scaffold(
        modifier = modifier,
        topBar = {
            TopNotificationsScreenBar(
                onBackClick = onBackClick,
                markAllEnabled = unreadCount > 0,
                onMarkAllReadClick = onMarkAllReadClick
            )
        },
        snackbarHost = { SnackbarHost(hostState = snackbarHostState) }
    ) { innerPadding ->
        Column(
            modifier = Modifier
                .fillMaxSize()
                .padding(innerPadding)
        ) {
            NotificationFilterChips(
                selected = filter,
                onSelected = onFilterSelected
            )

            when (state) {
                NotificationsUiState.Loading -> CenteredContent {
                    CircularProgressIndicator()
                }

                NotificationsUiState.Error -> CenteredContent {
                    Text(
                        text = stringResource(R.string.notifications_error),
                        style = MaterialTheme.typography.bodyLarge,
                        color = MaterialTheme.colorScheme.onSurface
                    )
                    Spacer(modifier = Modifier.height(12.dp))
                    Button(onClick = onRetryClick) {
                        Text(stringResource(R.string.action_retry))
                    }
                }

                is NotificationsUiState.Success -> NotificationsList(
                    state = state,
                    onNotificationClick = onNotificationClick
                )
            }
        }
    }
}

@Composable
private fun NotificationsList(
    state: NotificationsUiState.Success,
    onNotificationClick: (Notification) -> Unit
) {
    LazyColumn(
        modifier = Modifier.fillMaxSize(),
        contentPadding = PaddingValues(start = 16.dp, end = 16.dp, top = 4.dp, bottom = 24.dp),
        verticalArrangement = Arrangement.spacedBy(10.dp)
    ) {
        if (state.groups.isEmpty()) {
            item(key = "empty") {
                Text(
                    text = stringResource(
                        if (state.hasAny) R.string.notifications_empty_filter
                        else R.string.notifications_empty
                    ),
                    style = MaterialTheme.typography.bodyMedium,
                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                    modifier = Modifier.padding(vertical = 24.dp)
                )
            }
        }

        state.groups.forEach { group ->
            item(key = "header-${group.date}") {
                NotificationGroupHeader(
                    date = group.date,
                    today = state.today,
                    unreadCount = group.unreadCount
                )
            }

            items(group.items, key = { it.id }) { notification ->
                NotificationCard(
                    notification = notification,
                    showTime = group.date == state.today,
                    onClick = { onNotificationClick(notification) },
                    modifier = Modifier.animateItem()
                )
            }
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
