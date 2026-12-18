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
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.Add
import androidx.compose.material3.Button
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.FloatingActionButton
import androidx.compose.material3.Icon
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
import com.example.mobile.subscriptions.domain.model.BankCard
import com.example.mobile.subscriptions.ui.components.Cards.AddCardSheet
import com.example.mobile.subscriptions.ui.components.Cards.BankCardItem
import com.example.mobile.subscriptions.ui.components.Cards.DeleteCardDialog
import com.example.mobile.subscriptions.ui.components.Cards.LinkCardSheet
import com.example.mobile.subscriptions.ui.components.ScreenTopBar
import com.example.mobile.subscriptions.ui.viewmodel.CardsEvent
import com.example.mobile.subscriptions.ui.viewmodel.CardsUiState
import com.example.mobile.subscriptions.ui.viewmodel.CardsViewModel
import org.koin.androidx.compose.koinViewModel

@Composable
fun CardsScreen(
    modifier: Modifier = Modifier,
    onBackClick: () -> Unit = {},
    viewModel: CardsViewModel = koinViewModel()
) {
    val uiState by viewModel.uiState.collectAsStateWithLifecycle()
    val form by viewModel.form.collectAsStateWithLifecycle()
    val picker by viewModel.picker.collectAsStateWithLifecycle()
    val snackbarHostState = remember { SnackbarHostState() }
    val context = LocalContext.current

    LaunchedEffect(viewModel) {
        viewModel.events.collect { event ->
            val text = when (event) {
                is CardsEvent.ShowMessage -> event.text
                CardsEvent.CardAdded -> context.getString(R.string.cards_added)
                is CardsEvent.CardLinked -> {
                    val found = event.foundSubscriptions
                    when {
                        found == null -> context.getString(R.string.cards_linked_pending)
                        found == 0 -> context.getString(R.string.cards_linked_none)
                        else -> {
                            val subscriptions = context.resources
                                .getQuantityString(R.plurals.subscriptions_count, found, found)
                            context.getString(R.string.cards_linked_found, subscriptions)
                        }
                    }
                }
                is CardsEvent.CardDeleted -> {
                    val count = event.deletedSubscriptions
                    if (count > 0) {
                        val subscriptions = context.resources
                            .getQuantityString(R.plurals.subscriptions_count, count, count)
                        context.getString(R.string.cards_deleted_with_subscriptions, subscriptions)
                    } else {
                        context.getString(R.string.cards_deleted)
                    }
                }
            }
            snackbarHostState.showSnackbar(text)
        }
    }

    val success = uiState as? CardsUiState.Success

    Scaffold(
        modifier = modifier,
        topBar = {
            ScreenTopBar(
                title = stringResource(R.string.cards_title),
                onBackClick = onBackClick
            )
        },
        snackbarHost = { SnackbarHost(snackbarHostState) },
        floatingActionButton = {
            if (success != null) {
                FloatingActionButton(
                    onClick = viewModel::onAddClick,
                    containerColor = MaterialTheme.colorScheme.primary,
                    contentColor = MaterialTheme.colorScheme.onPrimary,
                    shape = CircleShape
                ) {
                    Icon(
                        imageVector = Icons.Default.Add,
                        contentDescription = stringResource(R.string.cd_add_card)
                    )
                }
            }
        }
    ) { innerPadding ->
        Box(
            modifier = Modifier
                .fillMaxSize()
                .padding(innerPadding)
        ) {
            when (val state = uiState) {
                CardsUiState.Loading -> CenteredContent {
                    CircularProgressIndicator()
                }

                CardsUiState.Error -> CenteredContent {
                    Text(
                        text = stringResource(R.string.cards_error),
                        style = MaterialTheme.typography.bodyLarge,
                        color = MaterialTheme.colorScheme.onSurface
                    )
                    Spacer(modifier = Modifier.height(12.dp))
                    Button(onClick = viewModel::load) {
                        Text(stringResource(R.string.action_retry))
                    }
                }

                is CardsUiState.Success -> CardsList(
                    cards = state.cards,
                    deleteEnabled = !state.isActionRunning,
                    onDeleteClick = viewModel::onDeleteClick
                )
            }
        }
    }

    success?.cardToDelete?.let { card ->
        DeleteCardDialog(
            card = card,
            onConfirm = viewModel::onDeleteConfirmed,
            onDismiss = viewModel::onDeleteDismissed
        )
    }

    picker?.let { current ->
        LinkCardSheet(
            state = current,
            onCardClick = viewModel::onLinkClick,
            onManualClick = viewModel::onManualClick,
            onRetry = viewModel::loadAvailable,
            onDismiss = viewModel::onPickerDismissed
        )
    }

    form?.let { current ->
        AddCardSheet(
            form = current,
            onLast4Changed = viewModel::onLast4Changed,
            onCardTypeChanged = viewModel::onCardTypeChanged,
            onPaymentSystemChanged = viewModel::onPaymentSystemChanged,
            onBankNameChanged = viewModel::onBankNameChanged,
            onCardNameChanged = viewModel::onCardNameChanged,
            onSaveClick = viewModel::onSaveClick,
            onDismiss = viewModel::onFormDismissed
        )
    }
}

@Composable
private fun CardsList(
    cards: List<BankCard>,
    deleteEnabled: Boolean,
    onDeleteClick: (BankCard) -> Unit
) {
    if (cards.isEmpty()) {
        CenteredContent {
            Text(
                text = stringResource(R.string.cards_empty),
                style = MaterialTheme.typography.bodyLarge,
                color = MaterialTheme.colorScheme.onSurface,
                textAlign = TextAlign.Center
            )
            Spacer(modifier = Modifier.height(4.dp))
            Text(
                text = stringResource(R.string.cards_empty_hint),
                style = MaterialTheme.typography.bodyMedium,
                color = MaterialTheme.colorScheme.onSurfaceVariant,
                textAlign = TextAlign.Center
            )
        }
        return
    }

    LazyColumn(
        modifier = Modifier.fillMaxSize(),
        contentPadding = PaddingValues(start = 16.dp, end = 16.dp, top = 8.dp, bottom = 88.dp),
        verticalArrangement = Arrangement.spacedBy(10.dp)
    ) {
        items(cards, key = { it.id }) { card ->
            BankCardItem(
                card = card,
                deleteEnabled = deleteEnabled,
                onDeleteClick = { onDeleteClick(card) },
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