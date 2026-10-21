package com.example.mobile.subscriptions.ui.viewmodel

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.example.mobile.subscriptions.domain.model.SubscriptionDTO
import com.example.mobile.subscriptions.domain.model.SubscriptionFilters
import com.example.mobile.subscriptions.domain.model.SubscriptionStatus
import com.example.mobile.subscriptions.domain.model.chargeDatesIn
import com.example.mobile.subscriptions.domain.repository.SubscriptionRepository
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.Job
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.launch
import java.time.YearMonth

private const val DEMO_USER_ID = "demo"

private val UPCOMING_STATUSES = setOf(
    SubscriptionStatus.UPCOMING,
    SubscriptionStatus.TRIAL,
)

private val HIDDEN_STATUSES = setOf(
    SubscriptionStatus.HIDDEN,
    SubscriptionStatus.REJECTED,
    SubscriptionStatus.SUGGESTED
)

sealed interface MainUiState {
    data object Loading : MainUiState

    data class Success(
        val subscriptions: List<SubscriptionDTO>,
        val filterCandidates: List<SubscriptionDTO>,
        val totalPaid: Double,
        val totalUpcoming: Double,
        val paidCount: Int,
        val upcomingCount: Int,
        val totalCount: Int,
        val newFindingsCount: Int
    ) : MainUiState {
        val forecastTotal: Double get() = totalPaid + totalUpcoming

        val paidProgress: Float
            get() = if (forecastTotal > 0.0) (totalPaid / forecastTotal).toFloat() else 0f
    }

    data object Error : MainUiState
}

private data class MonthEntry(
    val subscription: SubscriptionDTO,
    val charges: Int
)

class MainViewModel(private val repository: SubscriptionRepository) : ViewModel() {

    private val _uiState = MutableStateFlow<MainUiState>(MainUiState.Loading)
    val uiState: StateFlow<MainUiState> = _uiState.asStateFlow()

    private val _searchQuery = MutableStateFlow("")
    val searchQuery: StateFlow<String> = _searchQuery.asStateFlow()

    private val _selectedMonth = MutableStateFlow(YearMonth.now())
    val selectedMonth: StateFlow<YearMonth> = _selectedMonth.asStateFlow()

    private val _filters = MutableStateFlow(SubscriptionFilters())
    val filters: StateFlow<SubscriptionFilters> = _filters.asStateFlow()

    private var allSubscriptions: List<SubscriptionDTO> = emptyList()
    private var loadJob: Job? = null

    init {
        loadSubscriptions()
    }

    fun loadSubscriptions() {
        loadJob?.cancel()
        loadJob = viewModelScope.launch {
            _uiState.value = MainUiState.Loading
            try {
                allSubscriptions = repository.getSubscriptions(DEMO_USER_ID)
                publishState()
            } catch (e: CancellationException) {
                throw e
            } catch (e: Exception) {
                _uiState.value = MainUiState.Error
            }
        }
    }

    fun onSearchQueryChanged(query: String) {
        _searchQuery.value = query
        republishIfLoaded()
    }

    fun onMonthSelected(monthNumber: Int) {
        _selectedMonth.value = _selectedMonth.value.withMonth(monthNumber)
        republishIfLoaded()
    }

    fun onFiltersApplied(filters: SubscriptionFilters) {
        _filters.value = filters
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
        if (_uiState.value is MainUiState.Success) publishState()
    }

    private fun publishState() {
        val month = _selectedMonth.value
        val query = _searchQuery.value.trim().lowercase()
        val filters = _filters.value

        val newFindingsCount = allSubscriptions.count { it.status == SubscriptionStatus.SUGGESTED}

        val inMonth = allSubscriptions
            .filter { it.status !in HIDDEN_STATUSES }
            .map { MonthEntry(it, it.chargeDatesIn(month).size) }
            .filter { it.charges > 0 }

        val paid = inMonth.filter { it.subscription.status == SubscriptionStatus.PAID }
        val upcoming = inMonth.filter { it.subscription.status in UPCOMING_STATUSES }

        val candidates = inMonth
            .map { it.subscription }
            .filter { query.isEmpty() || it.merchant_name.lowercase().contains(query) }
            .sortedBy { it.next_expected_date }

        _uiState.value = MainUiState.Success(
            subscriptions = candidates.filter(filters::matches),
            filterCandidates = candidates,
            totalPaid = paid.sumOf { it.subscription.amount * it.charges },
            totalUpcoming = upcoming.sumOf { it.subscription.amount * it.charges },
            paidCount = paid.size,
            upcomingCount = upcoming.size,
            totalCount = inMonth.size,
            newFindingsCount = newFindingsCount
        )
    }
}