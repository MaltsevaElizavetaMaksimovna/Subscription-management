package com.example.mobile.subscriptions.ui.viewmodel

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.example.mobile.subscriptions.domain.model.SortOption
import com.example.mobile.subscriptions.domain.model.SubscriptionDTO
import com.example.mobile.subscriptions.domain.model.SubscriptionStatus
import com.example.mobile.subscriptions.domain.repository.SubscriptionRepository
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.Job
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.launch
import kotlin.collections.sorted

sealed interface MySubscriptionsUiState {
    data object Loading : MySubscriptionsUiState

    data class Success(
        val subscriptions: List<SubscriptionDTO>,
        val availableCards: List<String>,
        val newFindingsCount: Int
    ) : MySubscriptionsUiState

    data object Error : MySubscriptionsUiState
}

private const val DEMO_USER_ID = "demo"

private val NOT_IN_LIST_STATUSES = setOf(
    SubscriptionStatus.HIDDEN,
    SubscriptionStatus.REJECTED,
    SubscriptionStatus.SUGGESTED
)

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

    private var allSubscriptions: List<SubscriptionDTO> = emptyList()
    private var loadJob: Job? = null

    init {
        loadSubscriptions()
    }

    fun loadSubscriptions() {
        loadJob?.cancel()
        loadJob = viewModelScope.launch {
            _uiState.value = MySubscriptionsUiState.Loading
            try {
                allSubscriptions = repository.getSubscriptions(DEMO_USER_ID)
                publishState()
            } catch (e: CancellationException) {
                throw e
            } catch (e: Exception) {
                _uiState.value = MySubscriptionsUiState.Error
            }
        }
    }

    fun onSearchQueryChanged(query: String) {
        _searchQuery.value = query
        republishIfLoaded()
    }

    fun onSortOptionApplied(option: SortOption) = onSortApplied(option, _selectedCard.value)

    fun onSortApplied(option: SortOption, card: String?) {
        _sortOption.value = option
        _selectedCard.value = card
        republishIfLoaded()
    }

    fun hideSubscription(id: String) = changeStatus(id, SubscriptionStatus.HIDDEN)

    fun rejectSubscription(id: String) = changeStatus(id, SubscriptionStatus.REJECTED)

    private fun changeStatus(id: String, status: SubscriptionStatus) {
        val previous = allSubscriptions
        allSubscriptions = previous.map { if (it.id == id) it.copy(status = status) else it }
        republishIfLoaded()

        viewModelScope.launch {
            try {
                repository.updateSubscriptionStatus(id, status)
            } catch (e: CancellationException) {
                throw e
            } catch (e: Exception) {
                allSubscriptions = previous
                republishIfLoaded()
            }
        }
    }

    private fun republishIfLoaded() {
        if (_uiState.value is MySubscriptionsUiState.Success) publishState()
    }

    private fun publishState() {
        val query = _searchQuery.value.trim().lowercase()

        val newFindingsCount = allSubscriptions.count { it.status == SubscriptionStatus.SUGGESTED }

        val tracked = allSubscriptions.filter { it.status !in NOT_IN_LIST_STATUSES }
        val cards = tracked.map { it.card_last4 }.distinct().sorted()

        val card = _selectedCard.value?.takeIf { it in cards }
        if (card != _selectedCard.value) _selectedCard.value = card

        _uiState.value = MySubscriptionsUiState.Success(
            subscriptions = tracked
                .filter { query.isEmpty() || it.merchant_name.lowercase().contains(query) }
                .filter { card == null || it.card_last4 == card }
                .sortedWith(_sortOption.value.comparator),
            availableCards = cards,
            newFindingsCount = newFindingsCount
        )
    }
}