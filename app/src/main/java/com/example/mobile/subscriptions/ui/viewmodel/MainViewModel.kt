package com.example.mobile.subscriptions.ui.viewmodel

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.example.mobile.subscriptions.domain.model.SubscriptionDTO
import com.example.mobile.subscriptions.domain.repository.SubscriptionRepository
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.launch

sealed interface MainUiState {
    object Loading : MainUiState
    data class Success(val subscriptions: List<SubscriptionDTO>) : MainUiState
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

    private fun applyFilter() {
        val query = _searchQuery.value.trim().lowercase()
        if (query.isEmpty()) {
            _uiState.value = MainUiState.Success(allSubscriptions)
        } else {
            val filtered = allSubscriptions.filter { sub ->
                val merchant_name_match = sub.merchant_name.lowercase().contains(query)

                merchant_name_match
            }
            _uiState.value = MainUiState.Success(filtered)
        }
    }
}