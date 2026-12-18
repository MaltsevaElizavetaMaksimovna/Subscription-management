package com.example.mobile.subscriptions.push

import android.util.Log
import com.example.mobile.subscriptions.domain.repository.PushTokenRepository
import com.example.mobile.subscriptions.domain.session.SessionManager
import com.google.firebase.messaging.FirebaseMessaging
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.SupervisorJob
import kotlinx.coroutines.launch
import kotlinx.coroutines.suspendCancellableCoroutine
import kotlinx.coroutines.sync.Mutex
import kotlinx.coroutines.sync.withLock
import kotlin.coroutines.resume

class PushRegistrar(
    private val pushTokens: PushTokenRepository,
    private val sessionManager: SessionManager
) {
    private val scope = CoroutineScope(SupervisorJob() + Dispatchers.Default)
    private val mutex = Mutex()

    fun registerCurrentToken() {
        scope.launch {
            val token = fetchToken() ?: return@launch
            register(token)
        }
    }

    fun onNewToken(token: String) {
        if (sessionManager.currentSession() == null) return
        scope.launch { register(token) }
    }

    private suspend fun register(token: String) {
        mutex.withLock {
            try {
                Log.d(TAG, "FCM token: $token")
                pushTokens.register(token)
                Log.d(TAG, "FCM-токен зарегистрирован на сервере")
            } catch (e: CancellationException) {
                throw e
            } catch (e: Exception) {
                Log.w(TAG, "Не удалось зарегистрировать FCM-токен", e)
            }
        }
    }

    private suspend fun fetchToken(): String? =
        try {
            suspendCancellableCoroutine<String?> { continuation ->
                FirebaseMessaging.getInstance().token.addOnCompleteListener { task ->
                    continuation.resume(if (task.isSuccessful) task.result else null)
                }
            }
        } catch (e: CancellationException) {
            throw e
        } catch (e: Exception) {
            Log.w(TAG, "Firebase недоступен", e)
            null
        }

    private companion object {
        const val TAG = "PushRegistrar"
    }
}