package com.example.mobile.subscriptions.ui.activity

import androidx.annotation.StringRes
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.Button
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.SnackbarHost
import androidx.compose.material3.SnackbarHostState
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.key
import androidx.compose.runtime.remember
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.unit.dp
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import com.example.mobile.subscriptions.R
import com.example.mobile.subscriptions.ui.components.Findings.FindingActions
import com.example.mobile.subscriptions.ui.components.Findings.FindingCard
import com.example.mobile.subscriptions.ui.components.Findings.FindingsProgress
import com.example.mobile.subscriptions.ui.components.Findings.FindingsTopBar
import com.example.mobile.subscriptions.ui.components.Findings.RejectReasonSheet
import com.example.mobile.subscriptions.ui.viewmodel.FindingsUiState
import com.example.mobile.subscriptions.ui.viewmodel.FindingsViewModel
import org.koin.androidx.compose.koinViewModel

@Composable
fun FindingsScreen(
    modifier: Modifier = Modifier,
    onBackClick: () -> Unit = {},
    viewModel: FindingsViewModel = koinViewModel()
) {
    val uiState by viewModel.uiState.collectAsStateWithLifecycle()
    val snackbarHostState = remember { SnackbarHostState() }

    LaunchedEffect(viewModel) {
        viewModel.events.collect { message -> snackbarHostState.showSnackbar(message) }
    }

    Box(modifier = modifier.fillMaxSize()) {
        Column(modifier = Modifier.fillMaxSize()) {
            FindingsTopBar(onBackClick = onBackClick)

            when (val state = uiState) {
                FindingsUiState.Loading -> CenteredContent {
                    CircularProgressIndicator()
                }

                FindingsUiState.Error -> StatusMessage(
                    messageRes = R.string.findings_error,
                    buttonRes = R.string.action_retry,
                    onButtonClick = viewModel::load
                )

                FindingsUiState.Empty -> StatusMessage(
                    messageRes = R.string.findings_empty,
                    buttonRes = R.string.findings_done,
                    onButtonClick = onBackClick
                )

                FindingsUiState.Finished -> StatusMessage(
                    messageRes = R.string.findings_finished,
                    buttonRes = R.string.findings_done,
                    onButtonClick = onBackClick
                )

                is FindingsUiState.Content -> FindingsContent(
                    state = state,
                    onConfirmClick = viewModel::onConfirmClick,
                    onRejectClick = viewModel::onRejectClick,
                    onLaterClick = viewModel::onLaterClick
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

    val content = uiState as? FindingsUiState.Content
    if (content?.showRejectSheet == true) {
        RejectReasonSheet(
            onSubmit = viewModel::onRejectSubmitted,
            onDismiss = viewModel::onRejectDismissed
        )
    }
}

@Composable
private fun FindingsContent(
    state: FindingsUiState.Content,
    onConfirmClick: () -> Unit,
    onRejectClick: () -> Unit,
    onLaterClick: () -> Unit
) {
    Column(modifier = Modifier.fillMaxSize()) {
        FindingsProgress(
            position = state.position,
            total = state.total,
            modifier = Modifier.padding(horizontal = 16.dp, vertical = 8.dp)
        )

        key(state.details.subscription.id) {
            Column(
                modifier = Modifier
                    .weight(1f)
                    .verticalScroll(rememberScrollState())
                    .padding(horizontal = 16.dp, vertical = 8.dp)
            ) {
                FindingCard(details = state.details)
            }
        }

        FindingActions(
            enabled = !state.isActionRunning,
            onConfirmClick = onConfirmClick,
            onRejectClick = onRejectClick,
            onLaterClick = onLaterClick,
            modifier = Modifier.padding(horizontal = 16.dp, vertical = 12.dp)
        )
    }
}

@Composable
private fun StatusMessage(
    @StringRes messageRes: Int,
    @StringRes buttonRes: Int,
    onButtonClick: () -> Unit
) {
    CenteredContent {
        Text(
            text = stringResource(messageRes),
            style = MaterialTheme.typography.bodyLarge,
            color = MaterialTheme.colorScheme.onSurface
        )
        Spacer(modifier = Modifier.height(12.dp))
        Button(onClick = onButtonClick) {
            Text(stringResource(buttonRes))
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