package com.example.mobile.subscriptions.domain.session

import kotlinx.coroutines.flow.StateFlow

interface SessionManager {

    val state: StateFlow<SessionState>

    fun currentSession(): Session?

    fun accessToken(): String?

    fun onLoggedIn(session: Session)

    suspend fun refresh(failedAccessToken: String?): RefreshResult

    fun logout()
}

sealed interface RefreshResult {
    data class Success(val accessToken: String) : RefreshResult

    data object SessionEnded : RefreshResult

    data class Failed(val cause: Throwable) : RefreshResult
}

fun interface SessionRefresher {
    suspend fun refresh(refreshToken: String): Session
}