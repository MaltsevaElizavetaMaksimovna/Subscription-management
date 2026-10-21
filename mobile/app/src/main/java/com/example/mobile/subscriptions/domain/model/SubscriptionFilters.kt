package com.example.mobile.subscriptions.domain.model

enum class StatusFilter {
    PAID,
    UPCOMING,
    PRICE_INCREASED,
    TRIAL,
    SKIPPED;

    fun matches(subscription: SubscriptionDTO): Boolean = when (this) {
        PAID -> subscription.status == SubscriptionStatus.PAID
        UPCOMING -> subscription.status == SubscriptionStatus.UPCOMING
        PRICE_INCREASED -> subscription.isPriceIncreased
        TRIAL -> subscription.status == SubscriptionStatus.TRIAL
        SKIPPED -> subscription.status == SubscriptionStatus.SKIPPED
    }
}

data class SubscriptionFilters(
    val statuses: Set<StatusFilter> = emptySet(),
    val cadences: Set<Cadence> = emptySet(),
) {
    val activeCount: Int
        get() = statuses.size + cadences.size

    fun matches(subscription: SubscriptionDTO): Boolean {
        if (statuses.isNotEmpty() && statuses.none { it.matches(subscription) }) return false
        if (cadences.isNotEmpty() && subscription.cadence !in cadences) return false
        return true
    }
}