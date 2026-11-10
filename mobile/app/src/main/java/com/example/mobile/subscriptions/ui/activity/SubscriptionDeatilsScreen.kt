package com.example.mobile.subscriptions.ui.activity

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.material3.Button
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.SnackbarHost
import androidx.compose.material3.SnackbarHostState
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberUpdatedState
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.unit.dp
import androidx.lifecycle.compose.LifecycleResumeEffect
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import com.example.mobile.subscriptions.R
import com.example.mobile.subscriptions.ui.components.SubscriptionDetails.ExplanationBlock
import com.example.mobile.subscriptions.ui.components.SubscriptionDetails.NextExpendedDateBar
import com.example.mobile.subscriptions.ui.components.SubscriptionDetails.PriceHistoryGraph
import com.example.mobile.subscriptions.ui.components.SubscriptionDetails.RejectConfirmDialog
import com.example.mobile.subscriptions.ui.components.SubscriptionDetails.SubscriptionActionsBar
import com.example.mobile.subscriptions.ui.components.SubscriptionDetails.SubscriptionAlertBar
import com.example.mobile.subscriptions.ui.components.SubscriptionDetails.SubscriptionDetailsTopBar
import com.example.mobile.subscriptions.ui.components.SubscriptionDetails.SubscriptionHeaderCard
import com.example.mobile.subscriptions.ui.components.SubscriptionDetails.TransactionsHistory
import com.example.mobile.subscriptions.ui.viewmodel.DetailsDialog
import com.example.mobile.subscriptions.ui.viewmodel.DetailsEvent
import com.example.mobile.subscriptions.ui.viewmodel.DetailsUiState
import com.example.mobile.subscriptions.ui.viewmodel.SubscriptionDetailsViewModel
import org.koin.androidx.compose.koinViewModel
import org.koin.core.parameter.parametersOf

@Composable
fun SubscriptionDetailsScreen(
    subscriptionId: String,
    modifier: Modifier = Modifier,
    onBackClick: () -> Unit = {},
    onEditClick: (subscriptionId: String) -> Unit = {},
    viewModel: SubscriptionDetailsViewModel = koinViewModel(
        parameters = { parametersOf(subscriptionId) }
    )
) {
    val uiState by viewModel.uiState.collectAsStateWithLifecycle()
    val snackbarHostState = remember { SnackbarHostState() }
    val currentOnBack by rememberUpdatedState(onBackClick)

    LifecycleResumeEffect(viewModel) {
        viewModel.refresh()
        onPauseOrDispose { }
    }

    LaunchedEffect(viewModel) {
        viewModel.events.collect { event ->
            when (event) {
                is DetailsEvent.ShowMessage -> snackbarHostState.showSnackbar(event.text)
                DetailsEvent.NavigateBack -> currentOnBack()
            }
        }
    }

    Box(modifier = modifier.fillMaxSize()) {
        Column(modifier = Modifier.fillMaxSize()) {
            SubscriptionDetailsTopBar(onBackClick = onBackClick)

            when (val state = uiState) {
                DetailsUiState.Loading -> CenteredContent {
                    CircularProgressIndicator()
                }

                DetailsUiState.Error -> CenteredContent {
                    Text(
                        text = stringResource(R.string.details_error),
                        style = MaterialTheme.typography.bodyLarge,
                        color = MaterialTheme.colorScheme.onSurface
                    )
                    Spacer(modifier = Modifier.height(12.dp))
                    Button(onClick = viewModel::refresh) {
                        Text(stringResource(R.string.action_retry))
                    }
                }

                DetailsUiState.NotFound -> CenteredContent {
                    Text(
                        text = stringResource(R.string.details_not_available),
                        style = MaterialTheme.typography.bodyLarge,
                        color = MaterialTheme.colorScheme.onSurface
                    )
                    Spacer(modifier = Modifier.height(12.dp))
                    Button(onClick = onBackClick) {
                        Text(stringResource(R.string.cd_back))
                    }
                }

                is DetailsUiState.Success -> DetailsContent(
                    state = state,
                    onEditClick = { onEditClick(subscriptionId) },
                    onHideClick = viewModel::onHideClick,
                    onUnhideClick = viewModel::onUnhideClick,
                    onRejectClick = viewModel::onRejectClick,
                    onRetryHistory = viewModel::refresh
                )
            }
        }

        SnackbarHost(
            hostState = snackbarHostState,
            modifier = Modifier
                .align(Alignment.BottomCenter)
                .padding(16.dp)
        )
    }

    val dialog = (uiState as? DetailsUiState.Success)?.pendingDialog
    if (dialog == DetailsDialog.REJECT) {
        RejectConfirmDialog(
            onConfirm = viewModel::onRejectConfirmed,
            onDismiss = viewModel::onDialogDismissed
        )
    }
}

@Composable
private fun DetailsContent(
    state: DetailsUiState.Success,
    onEditClick: () -> Unit,
    onHideClick: () -> Unit,
    onUnhideClick: () -> Unit,
    onRejectClick: () -> Unit,
    onRetryHistory: () -> Unit
) {
    val details = state.details

    LazyColumn(
        modifier = Modifier.fillMaxSize(),
        contentPadding = PaddingValues(start = 16.dp, end = 16.dp, top = 8.dp, bottom = 24.dp),
        verticalArrangement = Arrangement.spacedBy(10.dp)
    ) {
        item(key = "header") {
            SubscriptionHeaderCard(subscription = details.subscription)
        }

        if (details.alerts.isNotEmpty()) {
            item(key = "alerts") {
                SubscriptionAlertBar(alerts = details.alerts)
            }
        }

        details.nextCharge?.let { nextCharge ->
            item(key = "next_charge") {
                NextExpendedDateBar(nextCharge = nextCharge)
            }
        }

        details.priceSeries?.let { series ->
            item(key = "price_graph") {
                PriceHistoryGraph(series = series)
            }
        }

        details.explanation?.let { text ->
            item(key = "explanation") {
                ExplanationBlock(text = text)
            }
        }

        item(key = "history") {
            TransactionsHistory(
                entries = details.payments,
                today = details.today,
                isError = state.historyFailed,
                onRetry = onRetryHistory
            )
        }

        item(key = "actions") {
            SubscriptionActionsBar(
                actions = details.actions,
                enabled = !state.isActionRunning,
                onEditClick = onEditClick,
                onHideClick = onHideClick,
                onUnhideClick = onUnhideClick,
                onRejectClick = onRejectClick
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