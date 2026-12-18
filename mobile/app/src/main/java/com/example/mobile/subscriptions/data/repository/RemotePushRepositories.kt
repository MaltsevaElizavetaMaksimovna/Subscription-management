package com.example.mobile.subscriptions.data.repository

import com.example.mobile.subscriptions.data.remote.api.DeviceApi
import com.example.mobile.subscriptions.data.remote.api.NotificationSettingsApi
import com.example.mobile.subscriptions.data.remote.dto.PushTokenRequest
import com.example.mobile.subscriptions.data.remote.mapper.toDomain
import com.example.mobile.subscriptions.data.remote.mapper.toDto
import com.example.mobile.subscriptions.data.remote.requireData
import com.example.mobile.subscriptions.data.remote.safeCall
import com.example.mobile.subscriptions.domain.model.NotificationSettings
import com.example.mobile.subscriptions.domain.repository.NotificationSettingsRepository
import com.example.mobile.subscriptions.domain.repository.PushTokenRepository

class RemoteNotificationSettingsRepository(
    private val api: NotificationSettingsApi
) : NotificationSettingsRepository {

    override suspend fun getSettings(): NotificationSettings =
        safeCall { api.getSettings() }.requireData().toDomain()

    override suspend fun saveSettings(settings: NotificationSettings): NotificationSettings =
        safeCall { api.saveSettings(settings.toDto()) }.requireData().toDomain()
}

class RemotePushTokenRepository(
    private val api: DeviceApi
) : PushTokenRepository {

    override suspend fun register(token: String) {
        safeCall { api.registerPushToken(PushTokenRequest(token = token, platform = PLATFORM)) }
    }

    override suspend fun unregister() {
        safeCall { api.deletePushToken() }
    }

    private companion object {
        const val PLATFORM = "android"
    }
}