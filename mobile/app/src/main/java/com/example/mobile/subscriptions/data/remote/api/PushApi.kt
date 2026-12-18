package com.example.mobile.subscriptions.data.remote.api

import com.example.mobile.subscriptions.data.remote.dto.ApiResponse
import com.example.mobile.subscriptions.data.remote.dto.NotificationSettingsDto
import com.example.mobile.subscriptions.data.remote.dto.PushTokenDeletedDto
import com.example.mobile.subscriptions.data.remote.dto.PushTokenRegisteredDto
import com.example.mobile.subscriptions.data.remote.dto.PushTokenRequest
import retrofit2.http.Body
import retrofit2.http.DELETE
import retrofit2.http.GET
import retrofit2.http.PUT

interface DeviceApi {

    @PUT("devices/push-token")
    suspend fun registerPushToken(@Body body: PushTokenRequest): ApiResponse<PushTokenRegisteredDto>

    @DELETE("devices/push-token")
    suspend fun deletePushToken(): ApiResponse<PushTokenDeletedDto>
}

interface NotificationSettingsApi {

    @GET("notifications/settings")
    suspend fun getSettings(): ApiResponse<NotificationSettingsDto>

    @PUT("notifications/settings")
    suspend fun saveSettings(@Body body: NotificationSettingsDto): ApiResponse<NotificationSettingsDto>
}