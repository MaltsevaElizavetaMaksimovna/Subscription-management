package com.example.mobile.subscriptions.data.remote.api

import com.example.mobile.subscriptions.data.remote.dto.ApiResponse
import com.example.mobile.subscriptions.data.remote.dto.CardDto
import com.example.mobile.subscriptions.data.remote.dto.LinkCardResponse
import retrofit2.http.GET
import retrofit2.http.POST
import retrofit2.http.Path
import retrofit2.http.Query

interface CardApi {
    @GET("cards")
    suspend fun getCards(@Query("include_inactive") includeInactive: Boolean): ApiResponse<List<CardDto>>

    @GET("cards/available")
    suspend fun getAvailableCards(): ApiResponse<List<CardDto>>

    @POST("cards/{id}/link")
    suspend fun linkCard(@Path("id") id: String): ApiResponse<LinkCardResponse>
}