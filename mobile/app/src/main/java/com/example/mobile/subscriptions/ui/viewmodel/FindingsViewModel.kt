package com.example.mobile.subscriptions.ui.viewmodel

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.example.mobile.subscriptions.data.remote.dto.ApiErrorCode
import com.example.mobile.subscriptions.domain.error.ApiException
import com.example.mobile.subscriptions.domain.error.toUserMessage
import com.example.mobile.subscriptions.domain.model.FindingDetails
import com.example.mobile.subscriptions.domain.model.HistoryItem
import com.example.mobile.subscriptions.domain.model.RejectReason
import com.example.mobile.subscriptions.domain.model.SubscriptionDTO
import com.example.mobile.subscriptions.domain.model.SubscriptionState
import com.example.mobile.subscriptions.domain.model.buildFindingDetails
import com.example.mobile.subscriptions.domain.repository.SubscriptionRepository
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

sealed interface FindingsUiState {
    data object Loading : FindingsUiState

    data class Content(
        val details: FindingDetails,
        val position: Int,
        val total: Int,
        val isActionRunning: Boolean = false,
        val showRejectSheet: Boolean = false
    ) : FindingsUiState

    data object Empty : FindingsUiState

    data object Finished : FindingsUiState

    data object Error : FindingsUiState
}

class FindingsViewModel(
    private val repository: SubscriptionRepository
) : ViewModel() {

    private val _uiState = MutableStateFlow<FindingsUiState>(FindingsUiState.Loading)
    val uiState: StateFlow<FindingsUiState> = _uiState.asStateFlow()

    private val _events = Channel<String>(Channel.BUFFERED)
    val events: Flow<String> = _events.receiveAsFlow()

    private var queue: List<SubscriptionDTO> = emptyList()
    private var index = 0
    private var loadJob: Job? = null

    init {
        load()
    }

    fun load() {
        loadJob?.cancel()
        loadJob = viewModelScope.launch {
            _uiState.value = FindingsUiState.Loading
            try {
                repository.ensureLoaded()
                val all = repository.subscriptions.value
                if (all == null) {
                    _uiState.value = FindingsUiState.Error
                    return@launch
                }
                queue = all
                    .filter { it.state == SubscriptionState.PENDING }
                    .sortedByDescending { it.confidence_score }
                index = 0
                showCurrent()
            } catch (e: CancellationException) {
                throw e
            } catch (e: Exception) {
                _uiState.value = FindingsUiState.Error
            }
        }
    }

    fun onConfirmClick() = runAction { repository.confirm(it.id) }

    fun onLaterClick() = runAction { }

    fun onRejectClick() = updateContent { it.copy(showRejectSheet = true) }

    fun onRejectDismissed() = updateContent { it.copy(showRejectSheet = false) }

    @Suppress("UNUSED_PARAMETER")
    fun onRejectSubmitted(reason: RejectReason, comment: String) {
        updateContent { it.copy(showRejectSheet = false) }
        // TODO: POST /subscriptions/{id}/reject
        runAction { repository.reject(it.id) }
    }

    private fun runAction(block: suspend (SubscriptionDTO) -> Unit) {
        val state = _uiState.value as? FindingsUiState.Content ?: return
        if (state.isActionRunning) return

        val item = state.details.subscription
        updateContent { it.copy(isActionRunning = true) }

        viewModelScope.launch {
            try {
                block(item)
                advance()
            } catch (e: CancellationException) {
                throw e
            } catch (e: Exception) {
                _events.send(e.toUserMessage())
                if (e is ApiException && e.code == ApiErrorCode.INVALID_STATE_TRANSITION) {
                    advance()
                } else {
                    updateContent { it.copy(isActionRunning = false) }
                }
            }
        }
    }

    private suspend fun advance() {
        index++
        showCurrent()
    }

    private suspend fun showCurrent() {
        val item = queue.getOrNull(index)
        _uiState.value = when {
            queue.isEmpty() -> FindingsUiState.Empty
            item == null -> FindingsUiState.Finished
            else -> FindingsUiState.Content(
                details = buildFindingDetails(item, loadHistory(item.id)),
                position = index + 1,
                total = queue.size
            )
        }
    }

    private suspend fun loadHistory(id: String): List<HistoryItem> =
        try {
            repository.getHistory(id)
        } catch (e: CancellationException) {
            throw e
        } catch (e: Exception) {
            emptyList()
        }

    private fun updateContent(transform: (FindingsUiState.Content) -> FindingsUiState.Content) {
        _uiState.update { state ->
            if (state is FindingsUiState.Content) transform(state) else state
        }
    }
}