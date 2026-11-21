package com.example.mobile.subscriptions.ui.viewmodel

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.example.mobile.subscriptions.data.remote.dto.ApiErrorCode
import com.example.mobile.subscriptions.domain.error.ApiException
import com.example.mobile.subscriptions.domain.error.toUserMessage
import com.example.mobile.subscriptions.domain.model.SubscriptionDTO
import com.example.mobile.subscriptions.domain.model.SubscriptionState
import com.example.mobile.subscriptions.domain.repository.SubscriptionRepository
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.Job
import kotlinx.coroutines.channels.Channel
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.launchIn
import kotlinx.coroutines.flow.onEach
import kotlinx.coroutines.flow.receiveAsFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch

enum class HiddenTab { HIDDEN, REJECTED }

sealed interface HiddenUiState {
    data object Loading : HiddenUiState

    data class Success(
        val hidden: List<SubscriptionDTO>,
        val rejected: List<SubscriptionDTO>
    ) : HiddenUiState

    data object Error : HiddenUiState
}

sealed interface HiddenEvent {
    data class ShowMessage(val text: String) : HiddenEvent

    data class Restored(val toFindings: Boolean) : HiddenEvent
}

class HiddenViewModel(
    private val repository: SubscriptionRepository
) : ViewModel() {

    private val _uiState = MutableStateFlow<HiddenUiState>(HiddenUiState.Loading)
    val uiState: StateFlow<HiddenUiState> = _uiState.asStateFlow()

    private val _selectedTab = MutableStateFlow(HiddenTab.HIDDEN)
    val selectedTab: StateFlow<HiddenTab> = _selectedTab.asStateFlow()

    private val _restoringIds = MutableStateFlow<Set<String>>(emptySet())
    val restoringIds: StateFlow<Set<String>> = _restoringIds.asStateFlow()

    private val _events = Channel<HiddenEvent>(Channel.BUFFERED)
    val events: Flow<HiddenEvent> = _events.receiveAsFlow()

    private var loadJob: Job? = null

    init {
        repository.subscriptions
            .onEach(::onSubscriptionsChanged)
            .launchIn(viewModelScope)
        load()
    }

    fun load() {
        loadJob?.cancel()
        loadJob = viewModelScope.launch {
            val hasData = _uiState.value is HiddenUiState.Success
            if (!hasData) _uiState.value = HiddenUiState.Loading
            try {
                repository.ensureLoaded()
            } catch (e: CancellationException) {
                throw e
            } catch (e: Exception) {
                if (hasData) _events.send(HiddenEvent.ShowMessage(e.toUserMessage()))
                else _uiState.value = HiddenUiState.Error
            }
        }
    }

    fun onTabSelected(tab: HiddenTab) {
        _selectedTab.value = tab
    }

    fun onRestoreClick(id: String) {
        if (id in _restoringIds.value) return
        _restoringIds.update { it + id }

        viewModelScope.launch {
            try {
                repository.restore(id)
                val restored = repository.subscriptions.value?.firstOrNull { it.id == id }
                _events.send(
                    HiddenEvent.Restored(toFindings = restored?.state == SubscriptionState.PENDING)
                )
            } catch (e: CancellationException) {
                throw e
            } catch (e: Exception) {
                _events.send(HiddenEvent.ShowMessage(e.toUserMessage()))
                if (e is ApiException && e.code == ApiErrorCode.INVALID_STATE_TRANSITION) {
                    refreshQuietly()
                }
            } finally {
                _restoringIds.update { it - id }
            }
        }
    }

    private fun onSubscriptionsChanged(list: List<SubscriptionDTO>?) {
        if (list == null) {
            _uiState.value = HiddenUiState.Loading
            return
        }
        val byName = compareBy(String.CASE_INSENSITIVE_ORDER, SubscriptionDTO::merchant_name)
        _uiState.value = HiddenUiState.Success(
            hidden = list.filter { it.state == SubscriptionState.HIDDEN }.sortedWith(byName),
            rejected = list.filter { it.state == SubscriptionState.REJECTED }.sortedWith(byName)
        )
    }

    private suspend fun refreshQuietly() {
        try {
            repository.refresh()
        } catch (e: CancellationException) {
            throw e
        } catch (e: Exception) {
        }
    }
}