package com.example.mobile.subscriptions.ui.viewmodel

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.example.mobile.subscriptions.domain.error.toUserMessage
import com.example.mobile.subscriptions.domain.model.NotificationSetting
import com.example.mobile.subscriptions.domain.model.NotificationSettings
import com.example.mobile.subscriptions.domain.repository.NotificationSettingsRepository
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.Job
import kotlinx.coroutines.channels.Channel
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.receiveAsFlow
import kotlinx.coroutines.launch

sealed interface NotificationSettingsUiState {
    data object Loading : NotificationSettingsUiState

    data class Success(
        val settings: NotificationSettings,
        val isSaving: Boolean = false
    ) : NotificationSettingsUiState

    data object Error : NotificationSettingsUiState
}

class NotificationSettingsViewModel(
    private val repository: NotificationSettingsRepository
) : ViewModel() {

    private val _uiState =
        MutableStateFlow<NotificationSettingsUiState>(NotificationSettingsUiState.Loading)
    val uiState: StateFlow<NotificationSettingsUiState> = _uiState.asStateFlow()

    private val _events = Channel<String>(Channel.BUFFERED)
    val events: Flow<String> = _events.receiveAsFlow()

    private var loadJob: Job? = null

    init {
        load()
    }

    fun load() {
        loadJob?.cancel()
        loadJob = viewModelScope.launch {
            _uiState.value = NotificationSettingsUiState.Loading
            try {
                _uiState.value = NotificationSettingsUiState.Success(repository.getSettings())
            } catch (e: CancellationException) {
                throw e
            } catch (e: Exception) {
                _uiState.value = NotificationSettingsUiState.Error
            }
        }
    }

    fun onToggle(setting: NotificationSetting, enabled: Boolean) {
        val state = _uiState.value as? NotificationSettingsUiState.Success ?: return
        if (state.isSaving || state.settings.isEnabled(setting) == enabled) return

        val before = state.settings
        val after = before.withEnabled(setting, enabled)
        _uiState.value = NotificationSettingsUiState.Success(after, isSaving = true)

        viewModelScope.launch {
            try {
                val saved = repository.saveSettings(after)
                _uiState.value = NotificationSettingsUiState.Success(saved)
            } catch (e: CancellationException) {
                throw e
            } catch (e: Exception) {
                _uiState.value = NotificationSettingsUiState.Success(before)
                _events.send(e.toUserMessage())
            }
        }
    }
}