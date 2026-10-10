package com.example.mobile.subscriptions.domain.repository

import com.example.mobile.subscriptions.domain.model.SubscriptionDTO

interface SubscriptionRepository {
    suspend fun getSubscriptions(userId: String): List<SubscriptionDTO>
    suspend fun getSubscription(id: String): SubscriptionDTO
//    suspend fun sendFeedback(id: String, )
}