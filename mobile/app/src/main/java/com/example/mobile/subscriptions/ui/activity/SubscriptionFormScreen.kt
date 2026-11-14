package com.example.mobile.subscriptions.ui.activity

import androidx.activity.compose.BackHandler
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.imePadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.Button
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedButton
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
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.tooling.preview.Preview
import androidx.compose.ui.unit.dp
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import com.example.mobile.subscriptions.R
import com.example.mobile.subscriptions.domain.model.BankCard
import com.example.mobile.subscriptions.domain.model.Cadence
import com.example.mobile.subscriptions.ui.components.Auth.AuthPrimaryButton
import com.example.mobile.subscriptions.ui.components.SubscriptionForm.AmountField
import com.example.mobile.subscriptions.ui.components.SubscriptionForm.CadenceSelector
import com.example.mobile.subscriptions.ui.components.SubscriptionForm.CardSelector
import com.example.mobile.subscriptions.ui.components.SubscriptionForm.DateField
import com.example.mobile.subscriptions.ui.components.SubscriptionForm.DiscardChangesDialog
import com.example.mobile.subscriptions.ui.components.SubscriptionForm.FieldError
import com.example.mobile.subscriptions.ui.components.SubscriptionForm.FormSection
import com.example.mobile.subscriptions.ui.components.SubscriptionForm.FormTopBar
import com.example.mobile.subscriptions.ui.components.SubscriptionForm.MergedSubscriptionDialog
import com.example.mobile.subscriptions.ui.components.SubscriptionForm.RecipientField
import com.example.mobile.subscriptions.ui.theme.SubscriptionsTheme
import com.example.mobile.subscriptions.ui.util.asString
import com.example.mobile.subscriptions.ui.viewmodel.FormDialog
import com.example.mobile.subscriptions.ui.viewmodel.FormEvent
import com.example.mobile.subscriptions.ui.viewmodel.FormFields
import com.example.mobile.subscriptions.ui.viewmodel.FormMode
import com.example.mobile.subscriptions.ui.viewmodel.FormUiState
import com.example.mobile.subscriptions.ui.viewmodel.SubscriptionFormViewModel
import org.koin.androidx.compose.koinViewModel
import org.koin.core.parameter.parametersOf
import java.time.LocalDate

@Composable
fun NewSubscriptionScreen(
    modifier: Modifier = Modifier,
    onBackClick: () -> Unit = {}
) {
    SubscriptionFormScreen(
        mode = FormMode.Create,
        modifier = modifier,
        onBackClick = onBackClick
    )
}

@Composable
fun ChangeSubscriptionScreen(
    subscriptionId: String,
    modifier: Modifier = Modifier,
    onBackClick: () -> Unit = {}
) {
    SubscriptionFormScreen(
        mode = FormMode.Edit(subscriptionId),
        modifier = modifier,
        onBackClick = onBackClick
    )
}

@Composable
private fun SubscriptionFormScreen(
    mode: FormMode,
    modifier: Modifier,
    onBackClick: () -> Unit,
    viewModel: SubscriptionFormViewModel = koinViewModel(
        parameters = { parametersOf(mode) }
    )
) {
    val uiState by viewModel.uiState.collectAsStateWithLifecycle()
    val snackbarHostState = remember { SnackbarHostState() }
    val currentOnBack by rememberUpdatedState(onBackClick)
    val content = uiState as? FormUiState.Content

    LaunchedEffect(viewModel) {
        viewModel.events.collect { event ->
            when (event) {
                is FormEvent.ShowMessage -> snackbarHostState.showSnackbar(event.text)
                FormEvent.NavigateBack -> currentOnBack()
            }
        }
    }

    BackHandler(enabled = content != null && (content.hasChanges || content.isSaving)) {
        viewModel.onBackClick()
    }

    val actions = remember(viewModel) {
        FormActions(
            onNameChange = viewModel::onNameChanged,
            onAmountChange = viewModel::onAmountChanged,
            onCadenceSelect = viewModel::onCadenceSelected,
            onDateSelect = viewModel::onDateSelected,
            onCardSelect = viewModel::onCardSelected,
            onSave = viewModel::onSaveClick,
            onCancel = viewModel::onBackClick
        )
    }

    Box(
        modifier = modifier
            .fillMaxSize()
            .imePadding()
    ) {
        Column(modifier = Modifier.fillMaxSize()) {
            FormTopBar(
                title = stringResource(
                    if (mode is FormMode.Edit) R.string.form_title_edit else R.string.form_title_new
                ),
                onBackClick = viewModel::onBackClick
            )

            when (val state = uiState) {
                FormUiState.Loading -> CenteredContent {
                    CircularProgressIndicator()
                }

                FormUiState.Error -> CenteredContent {
                    Text(
                        text = stringResource(R.string.form_error_load),
                        style = MaterialTheme.typography.bodyLarge,
                        color = MaterialTheme.colorScheme.onSurface
                    )
                    Spacer(modifier = Modifier.height(12.dp))
                    Button(onClick = viewModel::onRetry) {
                        Text(stringResource(R.string.action_retry))
                    }
                }

                FormUiState.NotFound -> CenteredContent {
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

                is FormUiState.Content -> FormContent(state = state, actions = actions)
            }
        }

        SnackbarHost(
            hostState = snackbarHostState,
            modifier = Modifier
                .align(Alignment.BottomCenter)
                .padding(16.dp)
        )
    }

    when (content?.pendingDialog) {
        FormDialog.DISCARD -> DiscardChangesDialog(
            onConfirm = viewModel::onDiscardConfirmed,
            onDismiss = viewModel::onDialogDismissed
        )

        FormDialog.MERGED -> MergedSubscriptionDialog(
            onDismiss = viewModel::onMergedAcknowledged
        )

        null -> Unit
    }
}

private class FormActions(
    val onNameChange: (String) -> Unit,
    val onAmountChange: (String) -> Unit,
    val onCadenceSelect: (Cadence) -> Unit,
    val onDateSelect: (LocalDate) -> Unit,
    val onCardSelect: (String) -> Unit,
    val onSave: () -> Unit,
    val onCancel: () -> Unit
)

@Composable
private fun FormContent(
    state: FormUiState.Content,
    actions: FormActions
) {
    val fields = state.fields
    val errors = state.errors

    Column(modifier = Modifier.fillMaxSize()) {
        Column(
            modifier = Modifier
                .weight(1f)
                .verticalScroll(rememberScrollState())
                .padding(horizontal = 16.dp, vertical = 8.dp),
            verticalArrangement = Arrangement.spacedBy(20.dp)
        ) {
            FormSection(title = stringResource(R.string.form_recipient)) {
                RecipientField(
                    name = fields.name,
                    onNameChange = actions.onNameChange,
                    readOnly = state.isEdit,
                    iconUrl = state.merchantIcon,
                    isError = errors.name != null
                )
                FieldError(errors.name?.asString())
            }

            FormSection(title = stringResource(R.string.form_amount)) {
                AmountField(
                    value = fields.amount,
                    onValueChange = actions.onAmountChange,
                    isError = errors.amount != null
                )
                FieldError(errors.amount?.asString())
            }

            FormSection(title = stringResource(R.string.form_cadence)) {
                CadenceSelector(
                    selected = fields.cadence,
                    onSelected = actions.onCadenceSelect
                )
                FieldError(errors.cadence?.asString())
            }

            FormSection(title = stringResource(R.string.form_date)) {
                DateField(
                    date = fields.date,
                    today = state.today,
                    minDate = state.today,
                    onDateSelected = actions.onDateSelect,
                    isError = errors.date != null
                )
                FieldError(errors.date?.asString())
            }

            FormSection(title = stringResource(R.string.form_card)) {
                if (state.cards.isEmpty()) {
                    Text(
                        text = stringResource(R.string.form_card_none),
                        style = MaterialTheme.typography.bodyMedium,
                        color = MaterialTheme.colorScheme.onSurfaceVariant
                    )
                } else {
                    CardSelector(
                        cards = state.cards,
                        selectedId = fields.cardId,
                        onSelected = actions.onCardSelect
                    )
                }
                FieldError(errors.card?.asString())
            }
        }

        Column(
            modifier = Modifier
                .fillMaxWidth()
                .padding(horizontal = 16.dp, vertical = 12.dp),
            verticalArrangement = Arrangement.spacedBy(8.dp)
        ) {
            AuthPrimaryButton(
                text = stringResource(R.string.form_save),
                onClick = actions.onSave,
                isLoading = state.isSaving
            )

            OutlinedButton(
                onClick = actions.onCancel,
                enabled = !state.isSaving,
                modifier = Modifier
                    .fillMaxWidth()
                    .height(52.dp),
                shape = RoundedCornerShape(16.dp)
            ) {
                Text(
                    text = stringResource(R.string.form_cancel),
                    style = MaterialTheme.typography.titleMedium,
                    fontWeight = FontWeight.Medium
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

private val NoActions = FormActions({}, {}, {}, {}, {}, {}, {})

private fun previewState(mode: FormMode, fields: FormFields) = FormUiState.Content(
    mode = mode,
    fields = fields,
    initial = fields,
    cards = listOf(BankCard("c1", "9082"), BankCard("c2", "4417")),
    today = LocalDate.of(2026, 11, 12)
)

@Preview(showBackground = true, backgroundColor = 0xFF0B0B0C, heightDp = 780)
@Composable
private fun PreviewFormCreate() {
    SubscriptionsTheme {
        FormContent(
            state = previewState(
                mode = FormMode.Create,
                fields = FormFields(
                    name = "Видеолекции",
                    amount = "590",
                    cadence = Cadence.MONTHLY,
                    date = LocalDate.of(2026, 11, 15),
                    cardId = "c1"
                )
            ),
            actions = NoActions
        )
    }
}

@Preview(showBackground = true, backgroundColor = 0xFF0B0B0C, heightDp = 780)
@Composable
private fun PreviewFormEdit() {
    SubscriptionsTheme {
        FormContent(
            state = previewState(
                mode = FormMode.Edit("3"),
                fields = FormFields(
                    name = "КиноМир",
                    amount = "899",
                    cadence = Cadence.MONTHLY,
                    date = LocalDate.of(2026, 11, 19),
                    cardId = "c2"
                )
            ),
            actions = NoActions
        )
    }
}
