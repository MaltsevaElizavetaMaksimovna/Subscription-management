package com.example.mobile.subscriptions.ui.viewmodel

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.example.mobile.subscriptions.data.remote.dto.ApiErrorCode
import com.example.mobile.subscriptions.domain.error.ApiException
import com.example.mobile.subscriptions.domain.error.toUserMessage
import com.example.mobile.subscriptions.domain.model.SubscriptionDetailsData
import com.example.mobile.subscriptions.domain.model.buildDetailsData
import com.example.mobile.subscriptions.domain.model.hasDetails
import com.example.mobile.subscriptions.domain.repository.CardRepository
import com.example.mobile.subscriptions.domain.repository.SubscriptionRepository
import com.example.mobile.subscriptions.domain.time.AppClock
import com.example.mobile.subscriptions.domain.time.UtcClock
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

sealed interface DetailsUiState {
    data object Loading : DetailsUiState

    data class Success(
        val details: SubscriptionDetailsData,
        val historyFailed: Boolean = false,
        val pendingDialog: DetailsDialog? = null,
        val isActionRunning: Boolean = false
    ) : DetailsUiState

    data object NotFound : DetailsUiState

    data object Error : DetailsUiState
}

enum class DetailsDialog { REJECT }

sealed interface DetailsEvent {
    data class ShowMessage(val text: String) : DetailsEvent
    data object NavigateBack : DetailsEvent
}

class SubscriptionDetailsViewModel(
    private val subscriptionId: String,
    private val repository: SubscriptionRepository,
    private val cardRepository: CardRepository,
    private val clock: AppClock = UtcClock
) : ViewModel() {

    private val _uiState = MutableStateFlow<DetailsUiState>(DetailsUiState.Loading)
    val uiState: StateFlow<DetailsUiState> = _uiState.asStateFlow()

    private val _events = Channel<DetailsEvent>(Channel.BUFFERED)
    val events: Flow<DetailsEvent> = _events.receiveAsFlow()

    private var loadJob: Job? = null

    fun refresh() {
        loadJob?.cancel()
        loadJob = viewModelScope.launch {
            val hasData = _uiState.value is DetailsUiState.Success
            if (!hasData) _uiState.value = DetailsUiState.Loading
            try {
                val loaded = fetchDetails()
                if (loaded == null) {
                    _uiState.value = DetailsUiState.NotFound
                } else {
                    _uiState.update { current ->
                        val keep = current as? DetailsUiState.Success
                        DetailsUiState.Success(
                            details = loaded.details,
                            historyFailed = loaded.historyFailed,
                            pendingDialog = keep?.pendingDialog,
                            isActionRunning = keep?.isActionRunning ?: false
                        )
                    }
                }
            } catch (e: CancellationException) {
                throw e
            } catch (e: Exception) {
                when {
                    e is ApiException && e.code == ApiErrorCode.SUBSCRIPTION_NOT_FOUND ->
                        _uiState.value = DetailsUiState.NotFound

                    hasData -> _events.trySend(DetailsEvent.ShowMessage(e.toUserMessage()))
                    else -> _uiState.value = DetailsUiState.Error
                }
            }
        }
    }

    fun onHideClick() = runAction(closeOnSuccess = true) { repository.hide(subscriptionId) }

    fun onUnhideClick() = runAction(closeOnSuccess = false) { repository.restore(subscriptionId) }

    fun onRejectClick() = updateSuccess { it.copy(pendingDialog = DetailsDialog.REJECT) }

    fun onRejectConfirmed() {
        updateSuccess { it.copy(pendingDialog = null) }
        runAction(closeOnSuccess = true) { repository.reject(subscriptionId) }
    }

    fun onDialogDismissed() = updateSuccess { it.copy(pendingDialog = null) }

    private class Loaded(val details: SubscriptionDetailsData, val historyFailed: Boolean)

    private suspend fun fetchDetails(): Loaded? = coroutineScope {
        val subscriptionJob = async { repository.getSubscription(subscriptionId) }
        val historyJob = async { softly { repository.getHistory(subscriptionId) } }
        val transactionsJob = async { softly { repository.getTransactions(subscriptionId) } }
        val cardsJob = async { softly { cardRepository.getCards() } }

        val subscription = subscriptionJob.await()
        if (!subscription.hasDetails) return@coroutineScope null

        val history = historyJob.await()
        val transactions = transactionsJob.await()
        val cardLast4ById = cardsJob.await().orEmpty().associate { it.id to it.last4 }

        Loaded(
            details = buildDetailsData(
                subscription = subscription,
                history = history.orEmpty(),
                transactions = transactions.orEmpty(),
                cardLast4ById = cardLast4ById,
                today = clock.today()
            ),
            historyFailed = history == null || transactions == null
        )
    }

    private fun runAction(closeOnSuccess: Boolean, block: suspend () -> Unit) {
        val state = _uiState.value as? DetailsUiState.Success ?: return
        if (state.isActionRunning) return

        updateSuccess { it.copy(isActionRunning = true) }
        viewModelScope.launch {
            try {
                block()
                if (closeOnSuccess) {
                    _events.send(DetailsEvent.NavigateBack)
                    return@launch
                }
                refresh()
            } catch (e: CancellationException) {
                throw e
            } catch (e: Exception) {
                _events.send(DetailsEvent.ShowMessage(e.toUserMessage()))
                if (e is ApiException && e.code == ApiErrorCode.INVALID_STATE_TRANSITION) refresh()
            }
            updateSuccess { it.copy(isActionRunning = false) }
        }
    }

    private fun updateSuccess(transform: (DetailsUiState.Success) -> DetailsUiState.Success) {
        _uiState.update { state ->
            if (state is DetailsUiState.Success) transform(state) else state
        }
    }

    private suspend fun <T> softly(block: suspend () -> T): T? =
        try {
            block()
        } catch (e: CancellationException) {
            throw e
        } catch (e: Exception) {
            null
        }
}