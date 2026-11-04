package com.example.mobile.subscriptions.data.session

import com.example.mobile.subscriptions.data.remote.dto.ApiErrorCode
import com.example.mobile.subscriptions.domain.error.ApiException
import com.example.mobile.subscriptions.domain.session.RefreshResult
import com.example.mobile.subscriptions.domain.session.Session
import com.example.mobile.subscriptions.domain.session.SessionManager
import com.example.mobile.subscriptions.domain.session.SessionRefresher
import com.example.mobile.subscriptions.domain.session.SessionState
import com.example.mobile.subscriptions.domain.session.SessionStorage
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.sync.Mutex
import kotlinx.coroutines.sync.withLock

class DefaultSessionManager(
    private val storage: SessionStorage,
    private val refresher: SessionRefresher = NoSessionRefresher
) : SessionManager {
    private val lock = Any()

    private val refreshMutex = Mutex()

    @Volatile
    private var session: Session? = storage.load()
    private val _state = MutableStateFlow(session.toState())
    override val state: StateFlow<SessionState> = _state.asStateFlow()

    override fun currentSession(): Session? = session

    override fun accessToken(): String? = session?.accessToken

    override fun onLoggedIn(session: Session) {
        synchronized(lock) { replace(session) }
    }

    override fun logout() {
        synchronized(lock) { clearLocked() }
    }

    override suspend fun refresh(failedAccessToken: String?): RefreshResult =
        refreshMutex.withLock {
            val current = session ?: return@withLock RefreshResult.SessionEnded

            if (failedAccessToken != null && current.accessToken != failedAccessToken) {
                return@withLock RefreshResult.Success(current.accessToken)
            }

            try {
                val fresh = refresher.refresh(current.refreshToken)
                synchronized(lock) {
                    if (session?.refreshToken != current.refreshToken) {
                        return@withLock RefreshResult.SessionEnded
                    }
                    replace(fresh)
                }
                RefreshResult.Success(fresh.accessToken)
            } catch (e: CancellationException) {
                throw e
            } catch (e: ApiException) {
                if (e.code in ApiErrorCode.RELOGIN_REQUIRED) {
                    synchronized(lock) {
                        if (session?.refreshToken == current.refreshToken) clearLocked()
                    }
                    RefreshResult.SessionEnded
                } else {
                    RefreshResult.Failed(e)
                }
            } catch (e: Exception) {
                RefreshResult.Failed(e)
            }
        }

    private fun replace(value: Session) {
        storage.save(value)
        session = value
        _state.value = value.toState()
    }

    private fun clearLocked() {
        storage.clear()
        session = null
        _state.value = SessionState.Unauthenticated
    }

    private fun Session?.toState(): SessionState =
        if (this == null) SessionState.Unauthenticated else SessionState.Authenticated(userId)
}

object NoSessionRefresher : SessionRefresher {
    override suspend fun refresh(refreshToken: String): Session =
        throw ApiException(ApiErrorCode.SESSION_EXPIRED, "Обновление сессии пока не подключено")
}