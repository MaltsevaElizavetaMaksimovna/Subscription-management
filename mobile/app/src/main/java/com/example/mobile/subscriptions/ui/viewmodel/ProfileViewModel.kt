package com.example.mobile.subscriptions.ui.viewmodel

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.example.mobile.subscriptions.domain.model.SubscriptionDTO
import com.example.mobile.subscriptions.domain.model.SubscriptionState
import com.example.mobile.subscriptions.domain.repository.AuthRepository
import com.example.mobile.subscriptions.domain.repository.SubscriptionRepository
import com.example.mobile.subscriptions.domain.session.SessionManager
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.SharingStarted
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.map
import kotlinx.coroutines.flow.stateIn
import kotlinx.coroutines.launch

class ProfileViewModel(
    sessionManager: SessionManager,
    private val authRepository: AuthRepository,
    subscriptionRepository: SubscriptionRepository
) : ViewModel() {

    private val session = sessionManager.currentSession()
    private val name = session?.displayName?.trim()?.takeIf { it.isNotEmpty() }
    private val email = session?.email.orEmpty()

    val title: String = name ?: email

    val subtitle: String? = if (name != null) email.takeIf { it.isNotEmpty() } else null

    val hiddenCount: StateFlow<Int> = subscriptionRepository.subscriptions
        .map(::countHiddenAndRejected)
        .stateIn(
            scope = viewModelScope,
            started = SharingStarted.WhileSubscribed(STOP_TIMEOUT_MS),
            initialValue = countHiddenAndRejected(subscriptionRepository.subscriptions.value)
        )

    private val _isLoggingOut = MutableStateFlow(false)
    val isLoggingOut: StateFlow<Boolean> = _isLoggingOut.asStateFlow()

    init {
        viewModelScope.launch {
            try {
                subscriptionRepository.ensureLoaded()
            } catch (e: CancellationException) {
                throw e
            } catch (e: Exception) {
            }
        }
    }

    fun logout() {
        if (_isLoggingOut.value) return
        _isLoggingOut.value = true
        viewModelScope.launch {
            try {
                authRepository.logout()
            } finally {
                _isLoggingOut.value = false
            }
        }
    }

    private fun countHiddenAndRejected(list: List<SubscriptionDTO>?): Int =
        list.orEmpty().count {
            it.state == SubscriptionState.HIDDEN || it.state == SubscriptionState.REJECTED
        }

    private companion object {
        const val STOP_TIMEOUT_MS = 5_000L
    }
}