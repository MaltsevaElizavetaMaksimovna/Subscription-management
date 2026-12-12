package com.example.mobile.subscriptions.data.remote.api

import com.example.mobile.subscriptions.data.remote.dto.ApiResponse
import com.example.mobile.subscriptions.data.remote.dto.CreateSubscriptionRequest
import com.example.mobile.subscriptions.data.remote.dto.HistoryItemDto
import com.example.mobile.subscriptions.data.remote.dto.MonthHistoryDto
import com.example.mobile.subscriptions.data.remote.dto.SubscriptionDto
import com.example.mobile.subscriptions.data.remote.dto.TransactionDto
import com.example.mobile.subscriptions.data.remote.dto.UpdateSubscriptionRequest
import retrofit2.Response
import retrofit2.http.Body
import retrofit2.http.GET
import retrofit2.http.PATCH
import retrofit2.http.POST
import retrofit2.http.Path
import retrofit2.http.Query

interface SubscriptionApi {

    @GET("subscriptions")
    suspend fun getSubscriptions(
        @Query("limit") limit: Int,
        @Query("offset") offset: Int
    ): ApiResponse<List<SubscriptionDto>>

    @GET("subscriptions/with-history")
    suspend fun getSubscriptionsWithHistory(
        @Query("limit") limit: Int,
        @Query("offset") offset: Int
    ): ApiResponse<List<SubscriptionDto>>

    @GET("subscriptions/{id}")
    suspend fun getSubscription(@Path("id") id: String): ApiResponse<SubscriptionDto>

    @GET("subscriptions/{id}/history")
    suspend fun getHistory(@Path("id") id: String): ApiResponse<List<HistoryItemDto>>

    @GET("subscriptions/{id}/transactions")
    suspend fun getTransactions(@Path("id") id: String): ApiResponse<List<TransactionDto>>

    @POST("subscriptions/{id}/{action}")
    suspend fun act(
        @Path("id") id: String,
        @Path("action") action: String
    ): ApiResponse<SubscriptionDto>

    @POST("subscriptions")
    suspend fun createSubscription(
        @Body body: CreateSubscriptionRequest
    ): Response<ApiResponse<SubscriptionDto>>

    @PATCH("subscriptions/{id}")
    suspend fun updateSubscription(
        @Path("id") id: String,
        @Body body: UpdateSubscriptionRequest
    ): ApiResponse<SubscriptionDto>

    @GET("history")
    suspend fun getMonthHistory(@Query("month") month: String): ApiResponse<MonthHistoryDto>
}