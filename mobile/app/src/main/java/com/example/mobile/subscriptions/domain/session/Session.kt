package com.example.mobile.subscriptions.domain.session

import java.time.Instant

data class Session(
    val userId: String,
    val email: String,
    val displayName: String?,
    val accessToken: String,
    val accessExpiresAt: Instant,
    val refreshToken: String,
    val refreshExpiresAt: Instant
) {
    override fun toString(): String = "Session(userId=$userId)"
}

sealed interface SessionState {
    data class Authenticated(val userId: String) : SessionState
    data object Unauthenticated : SessionState
}
