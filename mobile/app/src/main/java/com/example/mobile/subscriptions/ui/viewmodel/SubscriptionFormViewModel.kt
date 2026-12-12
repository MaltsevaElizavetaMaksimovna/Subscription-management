package com.example.mobile.subscriptions.ui.viewmodel

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.example.mobile.subscriptions.R
import com.example.mobile.subscriptions.data.remote.dto.ApiErrorCode
import com.example.mobile.subscriptions.domain.error.ApiException
import com.example.mobile.subscriptions.domain.error.toUserMessage
import com.example.mobile.subscriptions.domain.model.BankCard
import com.example.mobile.subscriptions.domain.model.Cadence
import com.example.mobile.subscriptions.domain.model.CreateResult
import com.example.mobile.subscriptions.domain.model.NewSubscription
import com.example.mobile.subscriptions.domain.model.SubscriptionDTO
import com.example.mobile.subscriptions.domain.model.hasDetails
import com.example.mobile.subscriptions.domain.repository.CardRepository
import com.example.mobile.subscriptions.domain.repository.SubscriptionRepository
import com.example.mobile.subscriptions.domain.time.AppClock
import com.example.mobile.subscriptions.domain.time.UtcClock
import com.example.mobile.subscriptions.ui.util.UiMessage
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.Job
import kotlinx.coroutines.async
import kotlinx.coroutines.channels.Channel
import kotlinx.coroutines.coroutineScope
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.receiveAsFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch
import java.time.LocalDate

sealed interface FormMode {
    data object Create : FormMode
    data class Edit(val subscriptionId: String) : FormMode
}

data class FormFields(
    val name: String = "",
    val amount: String = "",
    val cadence: Cadence = Cadence.MONTHLY,
    val date: LocalDate? = null,
    val cardId: String? = null
)

data class FormErrors(
    val name: UiMessage? = null,
    val amount: UiMessage? = null,
    val cadence: UiMessage? = null,
    val date: UiMessage? = null,
    val card: UiMessage? = null
) {
    val hasAny: Boolean
        get() = name != null || amount != null || cadence != null || date != null || card != null
}

enum class FormDialog { DISCARD, MERGED }

sealed interface FormUiState {
    data object Loading : FormUiState

    data class Content(
        val mode: FormMode,
        val fields: FormFields,
        val initial: FormFields,
        val cards: List<BankCard>,
        val today: LocalDate,
        val merchantIcon: String? = null,
        val errors: FormErrors = FormErrors(),
        val isSaving: Boolean = false,
        val pendingDialog: FormDialog? = null
    ) : FormUiState {
        val isEdit: Boolean get() = mode is FormMode.Edit
        val hasChanges: Boolean get() = fields != initial
    }

    data object NotFound : FormUiState

    data object Error : FormUiState
}

sealed interface FormEvent {
    data class ShowMessage(val text: String) : FormEvent
    data object NavigateBack : FormEvent
}

class SubscriptionFormViewModel(
    private val mode: FormMode,
    private val repository: SubscriptionRepository,
    private val cardRepository: CardRepository,
    private val clock: AppClock = UtcClock
) : ViewModel() {

    private val _uiState = MutableStateFlow<FormUiState>(FormUiState.Loading)
    val uiState: StateFlow<FormUiState> = _uiState.asStateFlow()

    private val _events = Channel<FormEvent>(Channel.BUFFERED)
    val events: Flow<FormEvent> = _events.receiveAsFlow()

    private var original: SubscriptionDTO? = null
    private var loadJob: Job? = null

    init {
        load()
    }

    fun onRetry() = load()

    fun onNameChanged(value: String) = editFields {
        it.copy(fields = it.fields.copy(name = value), errors = it.errors.copy(name = null))
    }

    fun onAmountChanged(value: String) = editFields {
        it.copy(
            fields = it.fields.copy(amount = sanitizeAmountInput(value)),
            errors = it.errors.copy(amount = null)
        )
    }

    fun onCadenceSelected(cadence: Cadence) = editFields {
        it.copy(fields = it.fields.copy(cadence = cadence), errors = it.errors.copy(cadence = null))
    }

    fun onDateSelected(date: LocalDate) = editFields {
        it.copy(fields = it.fields.copy(date = date), errors = it.errors.copy(date = null))
    }

    fun onCardSelected(cardId: String) = editFields {
        it.copy(fields = it.fields.copy(cardId = cardId), errors = it.errors.copy(card = null))
    }

    fun onBackClick() {
        val state = _uiState.value
        if (state is FormUiState.Content) {
            if (state.isSaving) return
            if (state.hasChanges) {
                updateContent { it.copy(pendingDialog = FormDialog.DISCARD) }
                return
            }
        }
        _events.trySend(FormEvent.NavigateBack)
    }

    fun onDiscardConfirmed() {
        updateContent { it.copy(pendingDialog = null) }
        _events.trySend(FormEvent.NavigateBack)
    }

    fun onDialogDismissed() = updateContent { it.copy(pendingDialog = null) }

    fun onMergedAcknowledged() {
        _events.trySend(FormEvent.NavigateBack)
    }

    fun onSaveClick() {
        val state = _uiState.value as? FormUiState.Content ?: return
        if (state.isSaving) return

        val errors = validate(state)
        if (errors.hasAny) {
            updateContent { it.copy(errors = errors) }
            return
        }
        if (state.isEdit && !state.hasChanges) {
            _events.trySend(FormEvent.NavigateBack)
            return
        }

        val source = original
        if (state.isEdit && source == null) return

        updateContent { it.copy(isSaving = true, errors = FormErrors()) }
        viewModelScope.launch {
            try {
                if (source == null) {
                    when (repository.create(state.toNewSubscription())) {
                        is CreateResult.Created -> _events.send(FormEvent.NavigateBack)
                        is CreateResult.Merged ->
                            updateContent { it.copy(isSaving = false, pendingDialog = FormDialog.MERGED) }
                    }
                } else {
                    repository.update(source, state.toEdited(source))
                    _events.send(FormEvent.NavigateBack)
                }
            } catch (e: CancellationException) {
                throw e
            } catch (e: Exception) {
                onSaveFailed(e)
            }
        }
    }

    private fun load() {
        loadJob?.cancel()
        loadJob = viewModelScope.launch {
            _uiState.value = FormUiState.Loading
            try {
                _uiState.value = fetchContent() ?: FormUiState.NotFound
            } catch (e: CancellationException) {
                throw e
            } catch (e: Exception) {
                _uiState.value =
                    if (e is ApiException && e.code == ApiErrorCode.SUBSCRIPTION_NOT_FOUND) {
                        FormUiState.NotFound
                    } else {
                        FormUiState.Error
                    }
            }
        }
    }

    private suspend fun fetchContent(): FormUiState.Content? = coroutineScope {
        val cardsJob = async { cardRepository.getCards(includeInactive = false) }
        val subscriptionJob = (mode as? FormMode.Edit)?.let { edit ->
            async { repository.getSubscription(edit.subscriptionId) }
        }

        val cards = cardsJob.await()
        val subscription = subscriptionJob?.await()

        if (subscription != null && !subscription.hasDetails) return@coroutineScope null

        original = subscription
        val fields = subscription?.toFields(cards) ?: FormFields(cardId = cards.singleOrNull()?.id)
        FormUiState.Content(
            mode = mode,
            fields = fields,
            initial = fields,
            cards = cards,
            today = clock.today(),
            merchantIcon = subscription?.merchant_icon
        )
    }

    private fun validate(state: FormUiState.Content): FormErrors {
        val fields = state.fields
        return FormErrors(
            name = if (state.isEdit) null else validateSubscriptionName(fields.name),
            amount = validateAmount(fields.amount),
            date = validateNextDate(
                date = fields.date,
                today = state.today,
                unchangedFrom = if (state.isEdit) state.initial.date else null
            ),
            card = if (fields.cardId == null) UiMessage.Res(R.string.form_error_card_empty) else null
        )
    }

    private suspend fun onSaveFailed(e: Exception) {
        if (e is ApiException) {
            when (e.code) {
                ApiErrorCode.SUBSCRIPTION_NOT_FOUND -> {
                    _uiState.value = FormUiState.NotFound
                    return
                }

                ApiErrorCode.VALIDATION_ERROR -> {
                    val mapped = e.toFormErrors()
                    if (mapped.hasAny) {
                        updateContent { it.copy(isSaving = false, errors = mapped) }
                        return
                    }
                }

                ApiErrorCode.SUBSCRIPTION_EXISTS -> {
                    updateContent {
                        val errors = if (it.isEdit) {
                            it.errors.copy(cadence = UiMessage.Res(R.string.form_error_cadence_exists))
                        } else {
                            it.errors.copy(name = UiMessage.Res(R.string.form_error_exists))
                        }
                        it.copy(isSaving = false, errors = errors)
                    }
                    return
                }

                ApiErrorCode.CARD_NOT_FOUND -> {
                    val cards = try {
                        cardRepository.getCards(includeInactive = false)
                    } catch (c: CancellationException) {
                        throw c
                    } catch (ignored: Exception) {
                        null
                    }
                    updateContent {
                        it.copy(
                            isSaving = false,
                            cards = cards ?: it.cards,
                            fields = it.fields.copy(cardId = null),
                            errors = it.errors.copy(
                                card = UiMessage.Res(R.string.form_error_card_not_found)
                            )
                        )
                    }
                    return
                }
            }
        }
        updateContent { it.copy(isSaving = false) }
        _events.send(FormEvent.ShowMessage(e.toUserMessage()))
    }

    private fun editFields(transform: (FormUiState.Content) -> FormUiState.Content) {
        _uiState.update { state ->
            if (state is FormUiState.Content && !state.isSaving) transform(state) else state
        }
    }

    private fun updateContent(transform: (FormUiState.Content) -> FormUiState.Content) {
        _uiState.update { state ->
            if (state is FormUiState.Content) transform(state) else state
        }
    }
}

private fun SubscriptionDTO.toFields(cards: List<BankCard>) = FormFields(
    name = merchant_name,
    amount = formatAmountInput(amount),
    cadence = cadence,
    date = next_expected_date,
    cardId = cardUuid?.takeIf { id -> cards.any { it.id == id } }
        ?: cards.singleOrNull { it.last4 == card_id }?.id
)

private fun FormUiState.Content.toNewSubscription() = NewSubscription(
    merchantName = fields.name.trim(),
    amount = requireNotNull(parseAmount(fields.amount)).toDouble(),
    cadence = fields.cadence,
    nextExpectedDate = requireNotNull(fields.date),
    cardId = requireNotNull(fields.cardId)
)

private fun FormUiState.Content.toEdited(source: SubscriptionDTO): SubscriptionDTO {
    val card = cards.firstOrNull { it.id == fields.cardId }
    return source.copy(
        amount = requireNotNull(parseAmount(fields.amount)).toDouble(),
        cadence = fields.cadence,
        next_expected_date = requireNotNull(fields.date),
        cardUuid = fields.cardId,
        card_id = card?.last4 ?: source.card_id
    )
}

private fun ApiException.toFormErrors() = FormErrors(
    name = (details["merchant_name"] ?: details["title"])?.toFormMessage(),
    amount = details["amount"]?.toFormMessage(),
    cadence = details["cadence"]?.toFormMessage(),
    date = details["next_expected_date"]?.toFormMessage(),
    card = (details["card_id"] ?: details["card_last4"])?.toFormMessage()
)

private fun String.toFormMessage() = UiMessage.Raw(replaceFirstChar { it.uppercase() })
