@file:Suppress("PropertyName")

package com.example.mobile.subscriptions.data.remote.dto

import kotlinx.serialization.Serializable

@Serializable
data class NotificationSettingsDto(
    val price_increase: Boolean,
    val trial_ending: Boolean,
    val missed_charge: Boolean,
    val new_finding: Boolean,
    val upcoming_charge: Boolean
)

@Serializable
data class PushTokenRequest(
    val token: String,
    val platform: String
)

@Serializable
data class PushTokenRegisteredDto(
    val registered: Boolean = true
)

@Serializable
data class PushTokenDeletedDto(
    val deleted: Boolean = true
)