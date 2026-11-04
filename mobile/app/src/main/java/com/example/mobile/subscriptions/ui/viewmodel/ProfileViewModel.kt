package com.example.mobile.subscriptions.ui.viewmodel

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.example.mobile.subscriptions.domain.repository.AuthRepository
import com.example.mobile.subscriptions.domain.session.SessionManager
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.launch

class ProfileViewModel(
    sessionManager: SessionManager,
    private val authRepository: AuthRepository
) : ViewModel() {

    val email: String = sessionManager.currentSession()?.email.orEmpty()
    val displayName: String? = sessionManager.currentSession()?.displayName

    private val _isLoggingOut = MutableStateFlow(false)
    val isLoggingOut: StateFlow<Boolean> = _isLoggingOut.asStateFlow()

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
}