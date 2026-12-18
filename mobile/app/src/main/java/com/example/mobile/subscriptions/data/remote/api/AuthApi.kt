package com.example.mobile.subscriptions.data.remote.api

import com.example.mobile.subscriptions.data.remote.dto.ApiResponse
import com.example.mobile.subscriptions.data.remote.dto.LoginRequest
import com.example.mobile.subscriptions.data.remote.dto.RefreshRequest
import com.example.mobile.subscriptions.data.remote.dto.RegisterRequest
import com.example.mobile.subscriptions.data.remote.dto.TokensDto
import retrofit2.http.Body
import retrofit2.http.POST

interface AuthApi {
    @POST("auth/register")
    suspend fun register(@Body body: RegisterRequest): ApiResponse<TokensDto>

    @POST("auth/login")
    suspend fun login(@Body body: LoginRequest): ApiResponse<TokensDto>

    @POST("auth/refresh")
    suspend fun refresh(@Body body: RefreshRequest): ApiResponse<TokensDto>
}

interface AccountApi {
    @POST("auth/logout")
    suspend fun logout()
}