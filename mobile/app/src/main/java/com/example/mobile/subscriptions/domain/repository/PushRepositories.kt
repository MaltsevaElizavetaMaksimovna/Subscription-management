package com.example.mobile.subscriptions.domain.repository

import com.example.mobile.subscriptions.domain.model.NotificationSettings

interface NotificationSettingsRepository {
    suspend fun getSettings(): NotificationSettings

    suspend fun saveSettings(settings: NotificationSettings): NotificationSettings
}

interface PushTokenRepository {
    suspend fun register(token: String)

    suspend fun unregister()
}