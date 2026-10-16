package com.example.mobile.subscriptions.domain.model

enum class StatusFilter {
    PAID,
    UPCOMING,
    PRICE_INCREASED,
    TRIAL,
    SKIPPED,
    SUGGESTED;

    fun matches(subscription: SubscriptionDTO): Boolean = when (this) {
        PAID -> subscription.status == SubscriptionStatus.PAID
        UPCOMING -> subscription.status == SubscriptionStatus.UPCOMING
        PRICE_INCREASED -> subscription.isPriceIncreased
        TRIAL -> subscription.status == SubscriptionStatus.TRIAL
        SKIPPED -> subscription.status == SubscriptionStatus.SKIPPED
        SUGGESTED -> subscription.status == SubscriptionStatus.SUGGESTED
    }
}

data class SubscriptionFilters(
    val statuses: Set<StatusFilter> = emptySet(),
    val cadences: Set<Cadence> = emptySet(),
    val onlyConfirmed: Boolean = false
) {
    val activeCount: Int
        get() = statuses.size + cadences.size + if (onlyConfirmed) 1 else 0

    fun matches(subscription: SubscriptionDTO): Boolean {
        if (statuses.isNotEmpty() && statuses.none { it.matches(subscription) }) return false
        if (cadences.isNotEmpty() && subscription.cadence !in cadences) return false
        if (onlyConfirmed && subscription.status == SubscriptionStatus.SUGGESTED) return false
        return true
    }
}