package com.example.mobile.subscriptions.ui.viewmodel

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.example.mobile.subscriptions.domain.error.toUserMessage
import com.example.mobile.subscriptions.domain.model.MonthHistory
import com.example.mobile.subscriptions.domain.model.SubscriptionDTO
import com.example.mobile.subscriptions.domain.model.SubscriptionFilters
import com.example.mobile.subscriptions.domain.model.SubscriptionState
import com.example.mobile.subscriptions.domain.model.SubscriptionStatus
import com.example.mobile.subscriptions.domain.model.buildMonthStats
import com.example.mobile.subscriptions.domain.repository.SubscriptionRepository
import com.example.mobile.subscriptions.domain.time.AppClock
import com.example.mobile.subscriptions.domain.time.UtcClock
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
import java.time.YearMonth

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
        val newFindingsCount: Int,
        val totalOverdue: Double = 0.0,
        val overdueCount: Int = 0,
        val hasOtherCurrencies: Boolean = false
    ) : MainUiState {
        val forecastTotal: Double get() = totalPaid + totalUpcoming

        val paidProgress: Float
            get() = if (forecastTotal > 0.0) (totalPaid / forecastTotal).toFloat() else 0f
    }

    data object Error : MainUiState
}


class MainViewModel(
    private val repository: SubscriptionRepository,
    private val clock: AppClock = UtcClock
) : ViewModel() {

    private val _uiState = MutableStateFlow<MainUiState>(MainUiState.Loading)
    val uiState: StateFlow<MainUiState> = _uiState.asStateFlow()

    private val _searchQuery = MutableStateFlow("")
    val searchQuery: StateFlow<String> = _searchQuery.asStateFlow()

    private val _selectedMonth = MutableStateFlow(YearMonth.from(clock.today()))
    val selectedMonth: StateFlow<YearMonth> = _selectedMonth.asStateFlow()

    private val _filters = MutableStateFlow(SubscriptionFilters())
    val filters: StateFlow<SubscriptionFilters> = _filters.asStateFlow()

    private val _events = MutableSharedFlow<String>(extraBufferCapacity = 4)

    val events: SharedFlow<String> = _events.asSharedFlow()

    private var allSubscriptions: List<SubscriptionDTO>? = null
    private val historyCache = mutableMapOf<YearMonth, MonthHistory>()
    private var loadJob: Job? = null
    private var historyJob: Job? = null

    private var activeIds: Set<String>? = null

    init {
        repository.subscriptions
            .onEach(::onSubscriptionsChanged)
            .launchIn(viewModelScope)
        loadSubscriptions()
    }

    fun loadSubscriptions() {
        loadJob?.cancel()
        loadJob = viewModelScope.launch {
            val hasData = _uiState.value is MainUiState.Success
            if (!hasData) _uiState.value = MainUiState.Loading
            try {
                repository.ensureLoaded()
                historyCache.clear()
                fetchHistory(_selectedMonth.value)
            } catch (e: CancellationException) {
                throw e
            } catch (e: Exception) {
                if (hasData) _events.tryEmit(e.toUserMessage()) else _uiState.value =
                    MainUiState.Error
            }
        }
    }

    fun onSearchQueryChanged(query: String) {
        _searchQuery.value = query
        publish()
    }

    fun onMonthSelected(monthNumber: Int) {
        val month = _selectedMonth.value.withMonth(monthNumber)
        _selectedMonth.value = month
        if (historyCache.containsKey(month)) {
            publish()
            return
        }
        historyJob?.cancel()
        _uiState.value = MainUiState.Loading
        historyJob = viewModelScope.launch {
            try {
                fetchHistory(month)
            } catch (e: CancellationException) {
                throw e
            } catch (e: Exception) {
                _uiState.value = MainUiState.Error
            }
        }
    }

    fun onFiltersApplied(filters: SubscriptionFilters) {
        _filters.value = filters
        publish()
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
            historyCache.clear()
            activeIds = null
            _uiState.value = MainUiState.Loading
            return
        }
        val ids = list.filter { it.state == SubscriptionState.ACTIVE }.map { it.id }.toSet()
        val changed = activeIds != null && activeIds != ids
        activeIds = ids
        if (changed) reloadHistory() else publish()
    }

    private fun reloadHistory() {
        historyJob?.cancel()
        historyJob = viewModelScope.launch {
            try {
                historyCache.clear()
                fetchHistory(_selectedMonth.value)
            } catch (e: CancellationException) {
                throw e
            } catch (e: Exception) {
                _events.tryEmit(e.toUserMessage())
            }
        }
    }

    private suspend fun fetchHistory(month: YearMonth) {
        historyCache[month] = repository.getMonthHistory(month)
        if (month == _selectedMonth.value) publish()
    }

    private fun publish() {
        val subscriptions = allSubscriptions ?: return
        val month = _selectedMonth.value
        val history = historyCache[month] ?: return

        val query = _searchQuery.value.trim().lowercase()
        val filters = _filters.value

        val stats = buildMonthStats(month, clock.today(), subscriptions, history)

        val candidates = stats.entries
            .map { it.subscription }
            .filter { query.isEmpty() || it.merchant_name.lowercase().contains(query) }
            .sortedBy { it.next_expected_date }

        _uiState.value = MainUiState.Success(
            subscriptions = candidates.filter(filters::matches),
            filterCandidates = candidates,
            totalPaid = stats.totalPaid,
            totalUpcoming = stats.totalUpcoming,
            paidCount = stats.paidCount,
            upcomingCount = stats.upcomingCount,
            totalCount = stats.totalCount,
            newFindingsCount = subscriptions.count { it.status == SubscriptionStatus.SUGGESTED },
            totalOverdue = stats.totalOverdue,
            overdueCount = stats.overdueCount,
            hasOtherCurrencies = stats.hasOtherCurrencies
        )
    }
}
