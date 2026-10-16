package com.example.mobile.subscriptions.domain.repository

import com.example.mobile.subscriptions.domain.model.SubscriptionDTO
import com.example.mobile.subscriptions.domain.model.SubscriptionStatus

interface SubscriptionRepository {
    suspend fun getSubscriptions(userId: String): List<SubscriptionDTO>
    suspend fun getSubscription(id: String): SubscriptionDTO

    suspend fun updateSubscriptionStatus(id: String, status: SubscriptionStatus)
//    suspend fun sendFeedback(id: String, )
}