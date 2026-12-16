package com.example.mobile.subscriptions.data.remote.api

import com.example.mobile.subscriptions.data.remote.dto.ApiResponse
import com.example.mobile.subscriptions.data.remote.dto.CardDto
import com.example.mobile.subscriptions.data.remote.dto.CreateCardRequest
import com.example.mobile.subscriptions.data.remote.dto.DeleteCardResponse
import com.example.mobile.subscriptions.data.remote.dto.DetectionRunDto
import com.example.mobile.subscriptions.data.remote.dto.DetectionRunRequest
import com.example.mobile.subscriptions.data.remote.dto.LinkCardResponse
import retrofit2.Response
import retrofit2.http.Body
import retrofit2.http.DELETE
import retrofit2.http.GET
import retrofit2.http.POST
import retrofit2.http.Path
import retrofit2.http.Query

interface CardApi {

    @GET("cards")
    suspend fun getCards(@Query("include_inactive") includeInactive: Boolean): ApiResponse<List<CardDto>>

    @POST("cards")
    suspend fun createCard(@Body body: CreateCardRequest): ApiResponse<CardDto>

    @DELETE("cards/{id}")
    suspend fun deleteCard(@Path("id") id: String): Response<ApiResponse<DeleteCardResponse>>

    @GET("cards/available")
    suspend fun getAvailableCards(): ApiResponse<List<CardDto>>

    @POST("cards/{id}/link")
    suspend fun linkCard(@Path("id") id: String): ApiResponse<LinkCardResponse>

    @GET("detection/status")
    suspend fun getDetectionStatus(): ApiResponse<DetectionRunDto>

    @POST("detection/run")
    suspend fun runDetection(@Body body: DetectionRunRequest): ApiResponse<DetectionRunDto>
}