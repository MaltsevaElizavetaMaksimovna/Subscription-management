package com.example.mobile.subscriptions.ui.viewmodel

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.example.mobile.subscriptions.R
import com.example.mobile.subscriptions.domain.repository.AuthRepository
import com.example.mobile.subscriptions.ui.util.UiMessage
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch

data class RegistrationUiState(
    val email: String = "",
    val password: String = "",
    val passwordConfirm: String = "",
    val displayName: String = "",
    val emailError: UiMessage? = null,
    val passwordError: UiMessage? = null,
    val passwordConfirmError: UiMessage? = null,
    val displayNameError: UiMessage? = null,
    val generalError: UiMessage? = null,
    val isLoading: Boolean = false
)

class RegistrationViewModel(
    private val authRepository: AuthRepository
) : ViewModel() {

    private val _uiState = MutableStateFlow(RegistrationUiState())
    val uiState: StateFlow<RegistrationUiState> = _uiState.asStateFlow()

    fun onEmailChanged(value: String) {
        _uiState.update { it.copy(email = value, emailError = null, generalError = null) }
    }

    fun onPasswordChanged(value: String) {
        _uiState.update {
            it.copy(
                password = value,
                passwordError = null,
                passwordConfirmError = null,
                generalError = null
            )
        }
    }

    fun onPasswordConfirmChanged(value: String) {
        _uiState.update {
            it.copy(passwordConfirm = value, passwordConfirmError = null, generalError = null)
        }
    }

    fun onDisplayNameChanged(value: String) {
        _uiState.update { it.copy(displayName = value, displayNameError = null, generalError = null) }
    }

    fun onRegisterClick() {
        val state = _uiState.value
        if (state.isLoading) return

        val email = state.email.trim()
        val name = state.displayName.trim()

        val emailError = validateEmail(email)
        val passwordError = validateNewPassword(state.password)
        val confirmError =
            if (state.passwordConfirm != state.password) UiMessage.Res(R.string.auth_error_passwords_mismatch) else null
        val nameError =
            if (name.length > DISPLAY_NAME_MAX_LENGTH) UiMessage.Res(R.string.auth_error_name_too_long) else null

        if (emailError != null || passwordError != null || confirmError != null || nameError != null) {
            _uiState.update {
                it.copy(
                    emailError = emailError,
                    passwordError = passwordError,
                    passwordConfirmError = confirmError,
                    displayNameError = nameError
                )
            }
            return
        }

        _uiState.update { it.copy(isLoading = true, generalError = null) }
        viewModelScope.launch {
            try {
                authRepository.register(email, state.password, name.ifEmpty { null })
                _uiState.update { it.copy(isLoading = false) }
            } catch (e: CancellationException) {
                throw e
            } catch (e: Exception) {
                val failure = e.toAuthFailure()
                _uiState.update {
                    it.copy(
                        isLoading = false,
                        emailError = failure.email,
                        passwordError = failure.password,
                        displayNameError = failure.displayName,
                        generalError = failure.general
                    )
                }
            }
        }
    }
}