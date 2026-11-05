package com.example.mobile.subscriptions.ui.viewmodel

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.example.mobile.subscriptions.domain.error.toUserMessage
import com.example.mobile.subscriptions.domain.model.SortOption
import com.example.mobile.subscriptions.domain.model.SubscriptionDTO
import com.example.mobile.subscriptions.domain.model.SubscriptionStatus
import com.example.mobile.subscriptions.domain.model.isInMainLists
import com.example.mobile.subscriptions.domain.repository.SubscriptionRepository
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.Job
import kotlinx.coroutines.flow.MutableSharedFlow
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.SharedFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asSharedFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.launchIn
import kotlinx.coroutines.flow.onEach
import kotlinx.coroutines.launch

sealed interface MySubscriptionsUiState {
    data object Loading : MySubscriptionsUiState

    data class Success(
        val subscriptions: List<SubscriptionDTO>,
        val availableCards: List<String>,
        val newFindingsCount: Int
    ) : MySubscriptionsUiState

    data object Error : MySubscriptionsUiState
}

class MySubscriptionsViewModel(
    private val repository: SubscriptionRepository
) : ViewModel() {

    private val _uiState = MutableStateFlow<MySubscriptionsUiState>(MySubscriptionsUiState.Loading)
    val uiState: StateFlow<MySubscriptionsUiState> = _uiState.asStateFlow()

    private val _searchQuery = MutableStateFlow("")
    val searchQuery: StateFlow<String> = _searchQuery.asStateFlow()

    private val _sortOption = MutableStateFlow(SortOption.NAME)
    val sortOption: StateFlow<SortOption> = _sortOption.asStateFlow()

    private val _selectedCard = MutableStateFlow<String?>(null)
    val selectedCard: StateFlow<String?> = _selectedCard.asStateFlow()

    private val _events = MutableSharedFlow<String>(extraBufferCapacity = 4)

    val events: SharedFlow<String> = _events.asSharedFlow()

    private var allSubscriptions: List<SubscriptionDTO>? = null
    private var loadJob: Job? = null

    init {
        repository.subscriptions
            .onEach(::onSubscriptionsChanged)
            .launchIn(viewModelScope)
        loadSubscriptions()
    }
    fun loadSubscriptions() {
        loadJob?.cancel()
        loadJob = viewModelScope.launch {
            val hasData = _uiState.value is MySubscriptionsUiState.Success
            if (!hasData) _uiState.value = MySubscriptionsUiState.Loading
            try {
                repository.ensureLoaded()
            } catch (e: CancellationException) {
                throw e
            } catch (e: Exception) {
                if (hasData) _events.tryEmit(e.toUserMessage()) else _uiState.value = MySubscriptionsUiState.Error
            }
        }
    }

    fun onSearchQueryChanged(query: String) {
        _searchQuery.value = query
        publishState()
    }

    fun onSortOptionApplied(option: SortOption) = onSortApplied(option, _selectedCard.value)

    fun onSortApplied(option: SortOption, card: String?) {
        _sortOption.value = option
        _selectedCard.value = card
        publishState()
    }

    fun hideSubscription(id: String) = launchAction { repository.hide(id) }

    fun rejectSubscription(id: String) = launchAction { repository.reject(id) }

    private fun launchAction(block: suspend () -> Unit) {
        viewModelScope.launch {
            try {
                block()
            } catch (e: CancellationException) {
                throw e
            } catch (e: Exception) {
                _events.tryEmit(e.toUserMessage())
            }
        }
    }

    private fun onSubscriptionsChanged(list: List<SubscriptionDTO>?) {
        allSubscriptions = list
        if (list == null) {
            _uiState.value = MySubscriptionsUiState.Loading
        } else {
            publishState()
        }
    }

    private fun publishState() {
        val subscriptions = allSubscriptions ?: return
        val query = _searchQuery.value.trim().lowercase()

        val tracked = subscriptions.filter { it.status.isInMainLists }
        val cards = tracked.map { it.card_id }.filter { it.isNotBlank() }.distinct().sorted()

        val card = _selectedCard.value?.takeIf { it in cards }
        if (card != _selectedCard.value) _selectedCard.value = card

        _uiState.value = MySubscriptionsUiState.Success(
            subscriptions = tracked
                .filter { query.isEmpty() || it.merchant_name.lowercase().contains(query) }
                .filter { card == null || it.card_id == card }
                .sortedWith(_sortOption.value.comparator),
            availableCards = cards,
            newFindingsCount = subscriptions.count { it.status == SubscriptionStatus.SUGGESTED }
        )
    }
}
