package com.example.mobile.subscriptions.ui.viewmodel

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.example.mobile.subscriptions.domain.model.SubscriptionDTO
import com.example.mobile.subscriptions.domain.model.SubscriptionStatus
import com.example.mobile.subscriptions.domain.repository.SubscriptionRepository
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.launch

sealed interface MainUiState {
    object Loading : MainUiState
    data class Success(
        val subscriptions: List<SubscriptionDTO>,
        val totalPaid: Double,
        val totalUpcoming: Double,
        val paidCount: Int,
        val upcomingCount: Int
    ) : MainUiState

    data class Error(val message: String) : MainUiState
}

class MainViewModel(private val repository: SubscriptionRepository) : ViewModel() {
    private val _uiState = MutableStateFlow<MainUiState>(MainUiState.Loading)
    val uiState: StateFlow<MainUiState> = _uiState

    private val _searchQuery = MutableStateFlow("")
    val searchQuery: StateFlow<String> = _searchQuery

    private var allSubscriptions: List<SubscriptionDTO> = emptyList()

    init {
        loadSubscriptions()
    }

    fun loadSubscriptions() {
        viewModelScope.launch {
            _uiState.value = MainUiState.Loading
            try {
                allSubscriptions = repository.getSubscriptions("demo")
                applyFilter()
            } catch (e: Exception) {
                _uiState.value = MainUiState.Error("Ошибка")
            }
        }
    }

    fun onSearchQueryChanged(query: String) {
        _searchQuery.value = query
        applyFilter()
    }

    private fun applyFilter() {
        val query = _searchQuery.value.trim().lowercase()
        val filtered = if (query.isEmpty()) {
            allSubscriptions
        } else {
            allSubscriptions.filter { sub ->
                sub.merchant_name.lowercase().contains(query)
            }
        }

        val paidSubscriptions = filtered.filter {
            it.status == SubscriptionStatus.PAID
        }
        val upcomingSubscriptions = filtered.filter {
            it.status == SubscriptionStatus.UPCOMING || it.status == SubscriptionStatus.TRIAL
        }

        _uiState.value = MainUiState.Success(
            subscriptions = filtered,
            totalPaid = paidSubscriptions.sumOf { it.amount },
            totalUpcoming = upcomingSubscriptions.sumOf { it.amount },
            paidCount = paidSubscriptions.size,
            upcomingCount = upcomingSubscriptions.size
        )
    }
}