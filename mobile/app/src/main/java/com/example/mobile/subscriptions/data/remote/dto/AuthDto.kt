@file:Suppress("PropertyName")

package com.example.mobile.subscriptions.data.remote.dto

import kotlinx.serialization.Serializable

@Serializable
data class UserDto(
    val id: String,
    val email: String,
    val display_name: String? = null,
    val avatar_url: String? = null,
    val avatar_updated_at: String? = null,
    val created_at: String
)

@Serializable
data class TokensDto(
    val access_token: String,
    val token_type: String,
    val expires_in: Long,
    val refresh_token: String,
    val refresh_expires_in: Long,
    val user: UserDto
)

@Serializable
data class SessionDto(
    val id: String,
    val created_at: String,
    val last_used_at: String? = null,
    val user_agent: String? = null,
    val ip: String? = null,
    val current: Boolean
)

@Serializable
data class RegisterRequest(
    val email: String,
    val password: String,
    val display_name: String? = null
)

@Serializable
data class LoginRequest(
    val email: String,
    val password: String
)

@Serializable
data class RefreshRequest(
    val refresh_token: String
)

@Serializable
data class ChangePasswordRequest(
    val current_password: String,
    val new_password: String
)

@Serializable
data class UpdateProfileRequest(
    val display_name: String?
)