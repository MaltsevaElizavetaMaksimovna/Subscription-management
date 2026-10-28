@file:Suppress("PropertyName")

package com.example.mobile.subscriptions.data.remote.dto

/** Пользователь. avatar_url и avatar_updated_at появятся после реализации профиля (сейчас в ответе их нет). */
data class UserDto(
    val id: String,
    val email: String,
    val display_name: String? = null,
    val avatar_url: String? = null,
    val avatar_updated_at: String? = null, // RFC 3339
    val created_at: String // RFC 3339, например 2026-10-27T09:15:00.123Z
)

/** Ответ POST /auth/register, /auth/login, /auth/refresh. Время жизни — в секундах. */
data class TokensDto(
    val access_token: String,
    val token_type: String, // «Bearer»
    val expires_in: Long,
    val refresh_token: String,
    val refresh_expires_in: Long,
    val user: UserDto
)

/** Элемент GET /auth/sessions. */
data class SessionDto(
    val id: String,
    val created_at: String,
    val last_used_at: String? = null,
    val user_agent: String? = null,
    val ip: String? = null,
    val current: Boolean
)

// ---------- запросы ----------

/** POST /auth/register: email до 254 (сервер приводит к нижнему регистру), password 8–128, display_name до 100. */
data class RegisterRequest(
    val email: String,
    val password: String,
    val display_name: String? = null
)

data class LoginRequest(
    val email: String,
    val password: String
)

/** POST /auth/refresh: для мобильного клиента тело слать всегда. Параллельные refresh с одним токеном запрещены. */
data class RefreshRequest(
    val refresh_token: String
)

/** POST /auth/password/change. Ответ 204. Неверный текущий пароль: 400, details.current_password. */
data class ChangePasswordRequest(
    val current_password: String,
    val new_password: String
)

/**
 * PATCH /users/me. Здесь null нужно отправлять явно: пустая строка или null удаляют имя
 * (у запросов подписок наоборот, null не отправляется).
 */
data class UpdateProfileRequest(
    val display_name: String?
)