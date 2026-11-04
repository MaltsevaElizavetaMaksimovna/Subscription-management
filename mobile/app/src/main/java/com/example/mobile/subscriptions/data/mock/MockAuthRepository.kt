package com.example.mobile.subscriptions.data.mock

import com.example.mobile.subscriptions.data.remote.dto.ApiErrorCode
import com.example.mobile.subscriptions.data.remote.dto.TokensDto
import com.example.mobile.subscriptions.data.remote.dto.UserDto
import com.example.mobile.subscriptions.data.remote.mapper.toSession
import com.example.mobile.subscriptions.domain.error.ApiException
import com.example.mobile.subscriptions.domain.repository.AuthRepository
import com.example.mobile.subscriptions.domain.session.SessionManager
import java.time.Instant
import java.util.UUID

class MockAuthRepository(
    private val sessionManager: SessionManager,
    private val now: () -> Instant = Instant::now,
    private val failWith: (operation: String) -> ApiException? = { null },
    private val simulateLatency: suspend () -> Unit = {}
) : AuthRepository {

    private class Account(
        val id: String,
        val email: String,
        val password: String,
        val displayName: String?
    )

    private val accounts = mutableMapOf(
        DEMO_EMAIL to Account(
            id = "demo",
            email = DEMO_EMAIL,
            password = DEMO_PASSWORD,
            displayName = "Демо"
        )
    )

    override suspend fun login(email: String, password: String) {
        simulateLatency()
        fail(OP_LOGIN)

        val errors = linkedMapOf<String, String>()
        if (email.isBlank()) errors["email"] = "укажите почту"
        if (password.isEmpty()) errors["password"] = "укажите пароль"
        if (errors.isNotEmpty()) throw validationError(errors)

        val account = accounts[email.trim().lowercase()]
        if (account == null || account.password != password) {
            throw ApiException(ApiErrorCode.INVALID_CREDENTIALS, "Неверная почта или пароль")
        }
        sessionManager.onLoggedIn(tokensFor(account).toSession(now()))
    }

    override suspend fun register(email: String, password: String, displayName: String?) {
        simulateLatency()
        fail(OP_REGISTER)

        val normalizedEmail = email.trim().lowercase()
        val name = displayName?.trim()?.takeIf { it.isNotEmpty() }

        val errors = linkedMapOf<String, String>()
        if (normalizedEmail.length > 254 || !EMAIL_REGEX.matches(normalizedEmail)) {
            errors["email"] = "некорректный адрес почты"
        }
        if (password.length !in 8..128) errors["password"] =
            "пароль должен быть от 8 до 128 символов"
        if (name != null && name.length > 100) errors["display_name"] = "не больше 100 символов"
        if (errors.isNotEmpty()) throw validationError(errors)

        if (normalizedEmail in accounts) {
            throw ApiException(ApiErrorCode.EMAIL_TAKEN, "Эта почта уже зарегистрирована")
        }

        val account = Account(UUID.randomUUID().toString(), normalizedEmail, password, name)
        accounts[normalizedEmail] = account
        sessionManager.onLoggedIn(tokensFor(account).toSession(now()))
    }

    override suspend fun logout() {
        simulateLatency()
        sessionManager.logout()
    }

    private fun tokensFor(account: Account) = TokensDto(
        access_token = "mock-access-${UUID.randomUUID()}",
        token_type = "Bearer",
        expires_in = 900,
        refresh_token = "mock-refresh-${UUID.randomUUID()}",
        refresh_expires_in = 2_592_000,
        user = UserDto(
            id = account.id,
            email = account.email,
            display_name = account.displayName,
            created_at = now().toString()
        )
    )

    private fun validationError(details: Map<String, String>) =
        ApiException(ApiErrorCode.VALIDATION_ERROR, "Ошибка валидации данных", details)

    private fun fail(operation: String) {
        failWith(operation)?.let { throw it }
    }

    companion object {
        const val DEMO_EMAIL = "demo@example.com"
        const val DEMO_PASSWORD = "demo12345"

        private const val OP_LOGIN = "login"
        private const val OP_REGISTER = "register"
        private val EMAIL_REGEX = Regex("^[^@\\s]+@[^@\\s]+\\.[^@\\s]+$")
    }
}