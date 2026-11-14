package com.example.mobile.subscriptions.domain.model

sealed interface CreateResult {
    val subscription: SubscriptionDTO

    data class Created(override val subscription: SubscriptionDTO) : CreateResult

    data class Merged(override val subscription: SubscriptionDTO) : CreateResult
}
