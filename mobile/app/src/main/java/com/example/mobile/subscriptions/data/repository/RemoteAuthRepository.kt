package com.example.mobile.subscriptions.data.repository

import com.example.mobile.subscriptions.data.remote.api.AccountApi
import com.example.mobile.subscriptions.data.remote.api.AuthApi
import com.example.mobile.subscriptions.data.remote.dto.LoginRequest
import com.example.mobile.subscriptions.data.remote.dto.RegisterRequest
import com.example.mobile.subscriptions.data.remote.mapper.toSession
import com.example.mobile.subscriptions.data.remote.requireData
import com.example.mobile.subscriptions.data.remote.safeCall
import com.example.mobile.subscriptions.domain.repository.AuthRepository
import com.example.mobile.subscriptions.domain.repository.PushTokenRepository
import com.example.mobile.subscriptions.domain.session.SessionManager
import kotlinx.coroutines.CancellationException
import java.time.Instant

class RemoteAuthRepository(
    private val authApi: AuthApi,
    private val accountApi: AccountApi,
    private val pushTokens: PushTokenRepository,
    private val sessionManager: SessionManager,
    private val now: () -> Instant = Instant::now
) : AuthRepository {

    override suspend fun login(email: String, password: String) {
        val tokens = safeCall { authApi.login(LoginRequest(email, password)) }.requireData()
        sessionManager.onLoggedIn(tokens.toSession(now()))
    }

    override suspend fun register(email: String, password: String, displayName: String?) {
        val tokens = safeCall {
            authApi.register(RegisterRequest(email, password, displayName))
        }.requireData()
        sessionManager.onLoggedIn(tokens.toSession(now()))
    }

    override suspend fun logout() {
        try {
            pushTokens.unregister()
        } catch (e: CancellationException) {
            throw e
        } catch (e: Exception) {
        }
        try {
            safeCall { accountApi.logout() }
        } catch (e: CancellationException) {
            throw e
        } catch (e: Exception) {
        }
        sessionManager.logout()
    }
}