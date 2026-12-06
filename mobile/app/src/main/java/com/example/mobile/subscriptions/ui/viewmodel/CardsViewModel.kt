package com.example.mobile.subscriptions.ui.viewmodel

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.example.mobile.subscriptions.R
import com.example.mobile.subscriptions.data.remote.dto.ApiErrorCode
import com.example.mobile.subscriptions.domain.error.ApiException
import com.example.mobile.subscriptions.domain.error.toUserMessage
import com.example.mobile.subscriptions.domain.model.BankCard
import com.example.mobile.subscriptions.domain.model.CARD_LAST4_LENGTH
import com.example.mobile.subscriptions.domain.model.CARD_TEXT_MAX_LENGTH
import com.example.mobile.subscriptions.domain.model.CardType
import com.example.mobile.subscriptions.domain.model.DEFAULT_BANK_NAME
import com.example.mobile.subscriptions.domain.model.NewCard
import com.example.mobile.subscriptions.domain.model.PaymentSystem
import com.example.mobile.subscriptions.domain.repository.CardRepository
import com.example.mobile.subscriptions.domain.repository.SubscriptionRepository
import com.example.mobile.subscriptions.ui.util.UiMessage
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.Job
import kotlinx.coroutines.channels.Channel
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.receiveAsFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch

sealed interface CardsUiState {
    data object Loading : CardsUiState

    data class Success(
        val cards: List<BankCard>,
        val cardToDelete: BankCard? = null,
        val isActionRunning: Boolean = false
    ) : CardsUiState

    data object Error : CardsUiState
}

data class CardFormState(
    val last4: String = "",
    val cardType: CardType = CardType.DEBIT,
    val paymentSystem: PaymentSystem = PaymentSystem.MIR,
    val bankName: String = DEFAULT_BANK_NAME,
    val cardName: String = "",
    val last4Error: UiMessage? = null,
    val bankNameError: UiMessage? = null,
    val cardNameError: UiMessage? = null,
    val generalError: UiMessage? = null,
    val isSaving: Boolean = false
)

data class CardPickerState(
    val cards: List<BankCard> = emptyList(),
    val isLoading: Boolean = true,
    val isError: Boolean = false,
    val linkingId: String? = null
)

sealed interface CardsEvent {
    data class ShowMessage(val text: String) : CardsEvent
    data object CardAdded : CardsEvent

    data class CardLinked(val foundSubscriptions: Int?) : CardsEvent
    data class CardDeleted(val deletedSubscriptions: Int) : CardsEvent
}

class CardsViewModel(
    private val cardRepository: CardRepository,
    private val subscriptionRepository: SubscriptionRepository
) : ViewModel() {

    private val _uiState = MutableStateFlow<CardsUiState>(CardsUiState.Loading)
    val uiState: StateFlow<CardsUiState> = _uiState.asStateFlow()

    private val _form = MutableStateFlow<CardFormState?>(null)
    val form: StateFlow<CardFormState?> = _form.asStateFlow()

    private val _picker = MutableStateFlow<CardPickerState?>(null)
    val picker: StateFlow<CardPickerState?> = _picker.asStateFlow()

    private val _events = Channel<CardsEvent>(Channel.BUFFERED)
    val events: Flow<CardsEvent> = _events.receiveAsFlow()

    private var loadJob: Job? = null

    init {
        load()
    }

    fun load() {
        loadJob?.cancel()
        loadJob = viewModelScope.launch {
            val hasData = _uiState.value is CardsUiState.Success
            if (!hasData) _uiState.value = CardsUiState.Loading
            try {
                val cards = cardRepository.getCards(includeInactive = false)
                _uiState.update { state ->
                    if (state is CardsUiState.Success) state.copy(cards = cards)
                    else CardsUiState.Success(cards)
                }
            } catch (e: CancellationException) {
                throw e
            } catch (e: Exception) {
                if (hasData) _events.send(CardsEvent.ShowMessage(e.toUserMessage()))
                else _uiState.value = CardsUiState.Error
            }
        }
    }


    fun onAddClick() {
        _picker.value = CardPickerState()
        loadAvailable()
    }

    fun loadAvailable() {
        viewModelScope.launch {
            _picker.update { it?.copy(isLoading = true, isError = false) }
            try {
                val available = cardRepository.getAvailableCards()
                _picker.update { it?.copy(cards = available, isLoading = false) }
            } catch (e: CancellationException) {
                throw e
            } catch (e: Exception) {
                _picker.update { it?.copy(isLoading = false, isError = true) }
            }
        }
    }

    fun onPickerDismissed() {
        if (_picker.value?.linkingId == null) _picker.value = null
    }

    fun onManualClick() {
        if (_picker.value?.linkingId != null) return
        _picker.value = null
        _form.value = CardFormState()
    }

    fun onLinkClick(card: BankCard) {
        val picker = _picker.value ?: return
        if (picker.linkingId != null) return

        _picker.update { it?.copy(linkingId = card.id) }
        viewModelScope.launch {
            try {
                val linked = cardRepository.linkCard(card.id)
                _picker.value = null
                _uiState.update { state ->
                    if (state is CardsUiState.Success) state.copy(cards = state.cards + linked.card)
                    else CardsUiState.Success(listOf(linked.card))
                }
                refreshSubscriptions()
                _events.send(CardsEvent.CardLinked(linked.foundSubscriptions))
            } catch (e: CancellationException) {
                throw e
            } catch (e: Exception) {
                _picker.update { it?.copy(linkingId = null) }
                _events.send(CardsEvent.ShowMessage(e.toUserMessage()))
                if (e is ApiException &&
                    (e.code == ApiErrorCode.CONFLICT || e.code == ApiErrorCode.CARD_NOT_FOUND)
                ) {
                    loadAvailable()
                    load()
                }
            }
        }
    }

    fun onFormDismissed() {
        _form.value = null
    }

    fun onLast4Changed(value: String) = updateForm {
        it.copy(
            last4 = value.filter { ch -> ch in '0'..'9' }.take(CARD_LAST4_LENGTH),
            last4Error = null,
            generalError = null
        )
    }

    fun onCardTypeChanged(type: CardType) = updateForm { it.copy(cardType = type) }

    fun onPaymentSystemChanged(system: PaymentSystem) = updateForm { it.copy(paymentSystem = system) }

    fun onBankNameChanged(value: String) =
        updateForm { it.copy(bankName = value, bankNameError = null, generalError = null) }

    fun onCardNameChanged(value: String) =
        updateForm { it.copy(cardName = value, cardNameError = null, generalError = null) }

    fun onSaveClick() {
        val form = _form.value ?: return
        if (form.isSaving) return

        val last4Error =
            if (form.last4.length != CARD_LAST4_LENGTH) UiMessage.Res(R.string.cards_error_last4) else null
        val bank = form.bankName.trim()
        val bankError = when {
            bank.isEmpty() -> UiMessage.Res(R.string.cards_error_bank_empty)
            bank.length > CARD_TEXT_MAX_LENGTH -> UiMessage.Res(R.string.cards_error_too_long)
            else -> null
        }
        val name = form.cardName.trim()
        val nameError =
            if (name.length > CARD_TEXT_MAX_LENGTH) UiMessage.Res(R.string.cards_error_too_long) else null

        if (last4Error != null || bankError != null || nameError != null) {
            updateForm {
                it.copy(last4Error = last4Error, bankNameError = bankError, cardNameError = nameError)
            }
            return
        }

        updateForm { it.copy(isSaving = true, generalError = null) }
        val newCard = NewCard(
            last4 = form.last4,
            cardType = form.cardType,
            paymentSystem = form.paymentSystem,
            bankName = bank,
            name = name.ifEmpty { null }
        )

        viewModelScope.launch {
            try {
                val card = cardRepository.addCard(newCard)
                _form.value = null
                _uiState.update { state ->
                    if (state is CardsUiState.Success) state.copy(cards = state.cards + card)
                    else CardsUiState.Success(listOf(card))
                }
                _events.send(CardsEvent.CardAdded)
            } catch (e: CancellationException) {
                throw e
            } catch (e: Exception) {
                if (_form.value == null) {
                    _events.send(CardsEvent.ShowMessage(e.toUserMessage()))
                    return@launch
                }
                val failure = e.toCardFormFailure()
                updateForm {
                    it.copy(
                        isSaving = false,
                        last4Error = failure.last4,
                        bankNameError = failure.bankName,
                        cardNameError = failure.cardName,
                        generalError = failure.general
                    )
                }
            }
        }
    }

    fun onDeleteClick(card: BankCard) = updateSuccess { it.copy(cardToDelete = card) }

    fun onDeleteDismissed() = updateSuccess { it.copy(cardToDelete = null) }

    fun onDeleteConfirmed() {
        val state = _uiState.value as? CardsUiState.Success ?: return
        val card = state.cardToDelete ?: return
        if (state.isActionRunning) return

        updateSuccess { it.copy(cardToDelete = null, isActionRunning = true) }
        viewModelScope.launch {
            try {
                val deletedSubscriptions = cardRepository.deleteCard(card.id)
                updateSuccess { s -> s.copy(cards = s.cards.filterNot { it.id == card.id }) }
                refreshSubscriptions()
                _events.send(CardsEvent.CardDeleted(deletedSubscriptions))
            } catch (e: CancellationException) {
                throw e
            } catch (e: Exception) {
                _events.send(CardsEvent.ShowMessage(e.toUserMessage()))
                if (e is ApiException && e.code == ApiErrorCode.CARD_NOT_FOUND) load()
            } finally {
                updateSuccess { it.copy(isActionRunning = false) }
            }
        }
    }

    private suspend fun refreshSubscriptions() {
        try {
            subscriptionRepository.refresh()
        } catch (e: CancellationException) {
            throw e
        } catch (e: Exception) {
        }
    }

    private fun updateForm(transform: (CardFormState) -> CardFormState) {
        _form.update { current -> current?.let(transform) }
    }

    private fun updateSuccess(transform: (CardsUiState.Success) -> CardsUiState.Success) {
        _uiState.update { state -> if (state is CardsUiState.Success) transform(state) else state }
    }
}

private data class CardFormFailure(
    val last4: UiMessage? = null,
    val bankName: UiMessage? = null,
    val cardName: UiMessage? = null,
    val general: UiMessage? = null
) {
    val hasFieldErrors: Boolean get() = last4 != null || bankName != null || cardName != null
}

private fun Throwable.toCardFormFailure(): CardFormFailure {
    if (this is ApiException && code == ApiErrorCode.VALIDATION_ERROR) {
        val failure = CardFormFailure(
            last4 = details["card_number"]?.toRawMessage(),
            bankName = details["bank_name"]?.toRawMessage(),
            cardName = details["card_name"]?.toRawMessage()
        )
        if (failure.hasFieldErrors) return failure
    }
    return CardFormFailure(general = UiMessage.Raw(toUserMessage()))
}

private fun String.toRawMessage() = UiMessage.Raw(replaceFirstChar { it.uppercase() })