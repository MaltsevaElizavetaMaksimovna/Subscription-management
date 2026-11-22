package com.example.mobile.subscriptions.ui.viewmodel

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.example.mobile.subscriptions.domain.error.toUserMessage
import com.example.mobile.subscriptions.domain.model.Notification
import com.example.mobile.subscriptions.domain.model.NotificationFilter
import com.example.mobile.subscriptions.domain.model.NotificationGroup
import com.example.mobile.subscriptions.domain.model.groupByDay
import com.example.mobile.subscriptions.domain.repository.NotificationRepository
import com.example.mobile.subscriptions.domain.time.AppClock
import com.example.mobile.subscriptions.domain.time.UtcClock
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
import kotlinx.coroutines.launch
import java.time.LocalDate

sealed interface NotificationsUiState {
    data object Loading : NotificationsUiState

    data class Success(
        val groups: List<NotificationGroup>,
        val unreadCount: Int,
        val hasAny: Boolean,
        val today: LocalDate
    ) : NotificationsUiState

    data object Error : NotificationsUiState
}

class NotificationsViewModel(
    private val repository: NotificationRepository,
    private val clock: AppClock = UtcClock
) : ViewModel() {

    private val _uiState = MutableStateFlow<NotificationsUiState>(NotificationsUiState.Loading)
    val uiState: StateFlow<NotificationsUiState> = _uiState.asStateFlow()

    private val _filter = MutableStateFlow(NotificationFilter.ALL)
    val filter: StateFlow<NotificationFilter> = _filter.asStateFlow()

    private val _events = Channel<String>(Channel.BUFFERED)
    val events: Flow<String> = _events.receiveAsFlow()

    private var allNotifications: List<Notification>? = null
    private var loadJob: Job? = null

    init {
        repository.notifications
            .onEach(::onNotificationsChanged)
            .launchIn(viewModelScope)
        load()
    }

    fun load() {
        loadJob?.cancel()
        loadJob = viewModelScope.launch {
            val hasData = _uiState.value is NotificationsUiState.Success
            if (!hasData) _uiState.value = NotificationsUiState.Loading
            try {
                repository.refresh()
            } catch (e: CancellationException) {
                throw e
            } catch (e: Exception) {
                if (hasData) _events.trySend(e.toUserMessage())
                else _uiState.value = NotificationsUiState.Error
            }
        }
    }

    fun onFilterSelected(filter: NotificationFilter) {
        _filter.value = filter
        publish()
    }

    fun onNotificationOpened(id: String) = launchAction { repository.markRead(id) }

    fun onMarkAllRead() = launchAction { repository.markAllRead() }

    private fun launchAction(block: suspend () -> Unit) {
        viewModelScope.launch {
            try {
                block()
            } catch (e: CancellationException) {
                throw e
            } catch (e: Exception) {
                _events.trySend(e.toUserMessage())
            }
        }
    }

    private fun onNotificationsChanged(list: List<Notification>?) {
        allNotifications = list
        if (list == null) {
            _uiState.value = NotificationsUiState.Loading
        } else {
            publish()
        }
    }

    private fun publish() {
        val all = allNotifications ?: return
        val filter = _filter.value

        _uiState.value = NotificationsUiState.Success(
            groups = all.filter(filter::matches).groupByDay(),
            unreadCount = all.count { !it.isRead },
            hasAny = all.isNotEmpty(),
            today = clock.today()
        )
    }
}