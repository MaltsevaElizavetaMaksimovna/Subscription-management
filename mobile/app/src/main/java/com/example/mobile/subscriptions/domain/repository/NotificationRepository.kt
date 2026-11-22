package com.example.mobile.subscriptions.domain.repository

import com.example.mobile.subscriptions.domain.model.Notification
import kotlinx.coroutines.flow.StateFlow

interface NotificationRepository {
    val notifications: StateFlow<List<Notification>?>

    suspend fun refresh()

    suspend fun markRead(id: String)

    suspend fun markAllRead()

    fun clear()
}