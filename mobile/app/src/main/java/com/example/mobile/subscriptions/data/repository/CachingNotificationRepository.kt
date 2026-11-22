package com.example.mobile.subscriptions.data.repository

import com.example.mobile.subscriptions.domain.model.Notification
import com.example.mobile.subscriptions.domain.repository.NotificationRepository
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.sync.Mutex
import kotlinx.coroutines.sync.withLock
import java.util.concurrent.atomic.AtomicInteger

abstract class CachingNotificationRepository : NotificationRepository {

    private val _notifications = MutableStateFlow<List<Notification>?>(null)
    final override val notifications: StateFlow<List<Notification>?> = _notifications.asStateFlow()

    private val loadMutex = Mutex()
    private val generation = AtomicInteger(0)

    protected abstract suspend fun fetchAll(): List<Notification>

    protected abstract suspend fun sendRead(id: String): Notification

    protected abstract suspend fun sendReadAll()

    final override suspend fun refresh() {
        loadMutex.withLock { load() }
    }

    final override suspend fun markRead(id: String) {
        val before = _notifications.value?.firstOrNull { it.id == id } ?: return
        if (before.isRead) return

        replace(before.copy(isRead = true))
        try {
            replace(sendRead(id))
        } catch (e: CancellationException) {
            throw e
        } catch (e: Exception) {
            replace(before)
            throw e
        }
    }

    final override suspend fun markAllRead() {
        val unreadIds = _notifications.value.orEmpty()
            .filterNot { it.isRead }
            .map { it.id }
            .toSet()
        if (unreadIds.isEmpty()) return

        _notifications.update { list -> list?.map { it.copy(isRead = true) } }
        try {
            sendReadAll()
        } catch (e: CancellationException) {
            throw e
        } catch (e: Exception) {
            _notifications.update { list ->
                list?.map { if (it.id in unreadIds) it.copy(isRead = false) else it }
            }
            throw e
        }
    }

    final override fun clear() {
        generation.incrementAndGet()
        _notifications.value = null
    }

    private suspend fun load() {
        val startedAt = generation.get()
        val loaded = fetchAll()
        if (startedAt != generation.get()) return

        val readIds = _notifications.value.orEmpty().filter { it.isRead }.map { it.id }.toSet()
        _notifications.value = loaded.map { if (it.id in readIds) it.copy(isRead = true) else it }
    }

    private fun replace(updated: Notification) {
        _notifications.update { list -> list?.map { if (it.id == updated.id) updated else it } }
    }
}