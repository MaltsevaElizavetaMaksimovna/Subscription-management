package com.example.mobile.subscriptions.domain.repository

interface AuthRepository {
    suspend fun login(email: String, password: String)

    suspend fun register(email: String, password: String, displayName: String? = null)

    suspend fun logout()
}