package com.example.mobile.subscriptions.domain.repository

import com.example.mobile.subscriptions.domain.model.SubscriptionDTO
import com.example.mobile.subscriptions.domain.model.SubscriptionStatus

interface SubscriptionRepository {
    suspend fun getSubscriptions(userId: String): List<SubscriptionDTO>
    suspend fun getSubscription(id: String): SubscriptionDTO

    suspend fun updateSubscriptionStatus(id: String, status: SubscriptionStatus)

    suspend fun confirmSubscription(id: String) {
        throw UnsupportedOperationException("confirmSubscription не реализован")
    }

    suspend fun restoreSubscription(id: String) {
        throw UnsupportedOperationException("restoreSubscription не реализован")
    }
}