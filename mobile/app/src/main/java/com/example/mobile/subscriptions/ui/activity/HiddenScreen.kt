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
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.Block
import androidx.compose.material.icons.filled.VisibilityOff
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
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.dp
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import com.example.mobile.subscriptions.R
import com.example.mobile.subscriptions.ui.components.Hidden.HiddenSubscriptionCard
import com.example.mobile.subscriptions.ui.components.ScreenTopBar
import com.example.mobile.subscriptions.ui.components.SegmentedControl
import com.example.mobile.subscriptions.ui.viewmodel.HiddenEvent
import com.example.mobile.subscriptions.ui.viewmodel.HiddenTab
import com.example.mobile.subscriptions.ui.viewmodel.HiddenUiState
import com.example.mobile.subscriptions.ui.viewmodel.HiddenViewModel
import org.koin.androidx.compose.koinViewModel

@Composable
fun HiddenScreen(
    modifier: Modifier = Modifier,
    onBackClick: () -> Unit = {},
    onSubscriptionClick: (subscriptionId: String) -> Unit = {},
    viewModel: HiddenViewModel = koinViewModel()
) {
    val uiState by viewModel.uiState.collectAsStateWithLifecycle()
    val selectedTab by viewModel.selectedTab.collectAsStateWithLifecycle()
    val restoringIds by viewModel.restoringIds.collectAsStateWithLifecycle()
    val snackbarHostState = remember { SnackbarHostState() }
    val context = LocalContext.current

    LaunchedEffect(viewModel) {
        viewModel.events.collect { event ->
            val text = when (event) {
                is HiddenEvent.ShowMessage -> event.text
                is HiddenEvent.Restored -> context.getString(
                    if (event.toFindings) R.string.hidden_restored_to_findings
                    else R.string.hidden_restored_to_list
                )
            }
            snackbarHostState.showSnackbar(text)
        }
    }

    Scaffold(
        modifier = modifier,
        topBar = {
            ScreenTopBar(
                title = stringResource(R.string.hidden_title),
                onBackClick = onBackClick
            )
        },
        snackbarHost = { SnackbarHost(snackbarHostState) }
    ) { innerPadding ->
        Column(
            modifier = Modifier
                .fillMaxSize()
                .padding(innerPadding)
        ) {
            when (val state = uiState) {
                HiddenUiState.Loading -> CenteredContent {
                    CircularProgressIndicator()
                }

                HiddenUiState.Error -> CenteredContent {
                    Text(
                        text = stringResource(R.string.list_error),
                        style = MaterialTheme.typography.bodyLarge,
                        color = MaterialTheme.colorScheme.onSurface
                    )
                    Spacer(modifier = Modifier.height(12.dp))
                    Button(onClick = viewModel::load) {
                        Text(stringResource(R.string.action_retry))
                    }
                }

                is HiddenUiState.Success -> HiddenContent(
                    state = state,
                    selectedTab = selectedTab,
                    restoringIds = restoringIds,
                    onTabSelected = viewModel::onTabSelected,
                    onSubscriptionClick = onSubscriptionClick,
                    onRestoreClick = viewModel::onRestoreClick
                )
            }
        }
    }
}

@Composable
private fun HiddenContent(
    state: HiddenUiState.Success,
    selectedTab: HiddenTab,
    restoringIds: Set<String>,
    onTabSelected: (HiddenTab) -> Unit,
    onSubscriptionClick: (String) -> Unit,
    onRestoreClick: (String) -> Unit
) {
    val items = if (selectedTab == HiddenTab.HIDDEN) state.hidden else state.rejected

    SegmentedControl(
        options = listOf(
            stringResource(R.string.hidden_tab_hidden, state.hidden.size),
            stringResource(R.string.hidden_tab_rejected, state.rejected.size)
        ),
        selectedIndex = selectedTab.ordinal,
        icons = listOf(Icons.Filled.VisibilityOff, Icons.Filled.Block),
        onSelect = { onTabSelected(HiddenTab.entries[it]) },
        modifier = Modifier.padding(horizontal = 16.dp, vertical = 8.dp)
    )

    if (items.isEmpty()) {
        CenteredContent {
            Text(
                text = stringResource(
                    if (selectedTab == HiddenTab.HIDDEN) R.string.hidden_empty_hidden
                    else R.string.hidden_empty_rejected
                ),
                style = MaterialTheme.typography.bodyLarge,
                color = MaterialTheme.colorScheme.onSurfaceVariant,
                textAlign = TextAlign.Center
            )
        }
        return
    }

    LazyColumn(
        modifier = Modifier.fillMaxSize(),
        contentPadding = PaddingValues(start = 16.dp, end = 16.dp, top = 4.dp, bottom = 24.dp),
        verticalArrangement = Arrangement.spacedBy(10.dp)
    ) {
        items(items, key = { it.id }) { subscription ->
            HiddenSubscriptionCard(
                subscription = subscription,
                isRestoring = subscription.id in restoringIds,
                onRestoreClick = { onRestoreClick(subscription.id) },
                onClick = if (selectedTab == HiddenTab.HIDDEN) {
                    { onSubscriptionClick(subscription.id) }
                } else {
                    null
                },
                modifier = Modifier.animateItem()
            )
        }
    }
}

@Composable
private fun CenteredContent(content: @Composable () -> Unit) {
    Column(
        modifier = Modifier
            .fillMaxSize()
            .padding(horizontal = 24.dp),
        horizontalAlignment = Alignment.CenterHorizontally,
        verticalArrangement = Arrangement.Center
    ) {
        content()
    }
}