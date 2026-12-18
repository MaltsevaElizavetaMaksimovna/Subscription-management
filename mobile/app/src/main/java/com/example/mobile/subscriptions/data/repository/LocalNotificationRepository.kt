package com.example.mobile.subscriptions.data.repository

import com.example.mobile.subscriptions.data.local.NotificationStore
import com.example.mobile.subscriptions.data.local.StoredNotification
import com.example.mobile.subscriptions.data.remote.dto.ApiErrorCode
import com.example.mobile.subscriptions.domain.error.ApiException
import com.example.mobile.subscriptions.domain.model.Notification
import com.example.mobile.subscriptions.domain.model.NotificationType
import com.example.mobile.subscriptions.domain.session.SessionManager
import com.example.mobile.subscriptions.push.PushPayload
import kotlinx.coroutines.CancellationException
import java.time.Instant

class LocalNotificationRepository(
    private val store: NotificationStore,
    private val sessionManager: SessionManager
) : CachingNotificationRepository() {

    override suspend fun fetchAll(): List<Notification> {
        val userId = sessionManager.currentSession()?.userId ?: return emptyList()
        return store.load()
            .filter { it.userId == userId }
            .mapNotNull { it.toDomainOrNull() }
    }

    override suspend fun sendRead(id: String): Notification {
        val updated = store.update { list ->
            list.map { if (it.id == id) it.copy(isRead = true) else it }
        }
        return updated.firstOrNull { it.id == id }?.toDomainOrNull()
            ?: throw ApiException(ApiErrorCode.NOTIFICATION_NOT_FOUND, "Уведомление не найдено")
    }

    override suspend fun sendReadAll() {
        val userId = sessionManager.currentSession()?.userId ?: return
        store.update { list ->
            list.map { if (it.userId == userId) it.copy(isRead = true) else it }
        }
    }

    suspend fun onPushReceived(push: PushPayload) {
        val userId = sessionManager.currentSession()?.userId ?: return
        val type = push.type?.takeIf { notificationTypeOf(it) != null } ?: return

        val record = StoredNotification(
            id = push.messageId,
            userId = userId,
            type = type,
            subscriptionId = push.subscriptionId,
            title = push.title,
            body = push.body,
            createdAtMillis = push.sentAtMillis
        )
        store.update { list ->
            if (list.any { it.id == record.id }) list
            else (listOf(record) + list).take(MAX_STORED)
        }

        try {
            refresh()
        } catch (e: CancellationException) {
            throw e
        } catch (e: Exception) {
        }
    }

    private fun StoredNotification.toDomainOrNull(): Notification? {
        val kind = notificationTypeOf(type) ?: return null
        return Notification(
            id = id,
            subscriptionId = subscriptionId,
            type = kind,
            title = title.orEmpty(),
            createdAt = Instant.ofEpochMilli(createdAtMillis),
            isRead = isRead,
            pushTitle = title,
            pushBody = body,
            fromPush = true
        )
    }

    private fun notificationTypeOf(wire: String): NotificationType? = when (wire) {
        "price_increase" -> NotificationType.PRICE_INCREASED
        "trial_ending" -> NotificationType.TRIAL_ENDING
        "missed_charge" -> NotificationType.MISSED_CHARGE
        "new_finding" -> NotificationType.NEW_FINDING
        "upcoming_charge" -> NotificationType.UPCOMING_CHARGE
        else -> null
    }

    private companion object {
        const val MAX_STORED = 100
    }
}