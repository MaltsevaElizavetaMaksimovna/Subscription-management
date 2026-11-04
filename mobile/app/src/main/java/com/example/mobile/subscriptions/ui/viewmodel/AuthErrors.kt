package com.example.mobile.subscriptions.ui.viewmodel

import com.example.mobile.subscriptions.R
import com.example.mobile.subscriptions.data.remote.dto.ApiErrorCode
import com.example.mobile.subscriptions.domain.error.ApiException
import com.example.mobile.subscriptions.domain.error.toUserMessage
import com.example.mobile.subscriptions.ui.util.UiMessage

private const val EMAIL_MAX_LENGTH = 254
private const val PASSWORD_MIN_LENGTH = 8
private const val PASSWORD_MAX_LENGTH = 128
const val DISPLAY_NAME_MAX_LENGTH = 100

private val EMAIL_REGEX = Regex("^[^@\\s]+@[^@\\s]+\\.[^@\\s]+$")

fun validateEmail(email: String): UiMessage? = when {
    email.isEmpty() -> UiMessage.Res(R.string.auth_error_email_empty)
    email.length > EMAIL_MAX_LENGTH || !EMAIL_REGEX.matches(email) ->
        UiMessage.Res(R.string.auth_error_email_invalid)
    else -> null
}

fun validateNewPassword(password: String): UiMessage? =
    if (password.length !in PASSWORD_MIN_LENGTH..PASSWORD_MAX_LENGTH) {
        UiMessage.Res(R.string.auth_error_password_length)
    } else {
        null
    }

data class AuthFailure(
    val email: UiMessage? = null,
    val password: UiMessage? = null,
    val displayName: UiMessage? = null,
    val general: UiMessage? = null
) {
    val hasFieldErrors: Boolean get() = email != null || password != null || displayName != null
}

fun Throwable.toAuthFailure(): AuthFailure {
    if (this !is ApiException) return AuthFailure(general = UiMessage.Raw(toUserMessage()))

    return when (code) {
        ApiErrorCode.VALIDATION_ERROR -> {
            val failure = AuthFailure(
                email = details["email"]?.toFieldMessage(),
                password = details["password"]?.toFieldMessage(),
                displayName = details["display_name"]?.toFieldMessage()
            )
            if (failure.hasFieldErrors) failure else AuthFailure(general = UiMessage.Raw(toUserMessage()))
        }

        ApiErrorCode.INVALID_CREDENTIALS ->
            AuthFailure(general = UiMessage.Res(R.string.auth_error_invalid_credentials))

        ApiErrorCode.EMAIL_TAKEN ->
            AuthFailure(email = UiMessage.Res(R.string.auth_error_email_taken))

        ApiErrorCode.RATE_LIMITED ->
            AuthFailure(general = UiMessage.Res(R.string.auth_error_rate_limited))

        else -> AuthFailure(general = UiMessage.Raw(toUserMessage()))
    }
}

private fun String.toFieldMessage() = UiMessage.Raw(replaceFirstChar { it.uppercase() })