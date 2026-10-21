package com.example.mobile.subscriptions.domain.model

private val byName: Comparator<SubscriptionDTO> =
    compareBy(String.CASE_INSENSITIVE_ORDER, SubscriptionDTO::merchant_name)

enum class SortOption(val comparator: Comparator<SubscriptionDTO>) {
    NAME(byName),

    CHARGE_DAY(compareBy<SubscriptionDTO> { it.next_expected_date.dayOfMonth }.then(byName)),

    AMOUNT_DESC(compareByDescending<SubscriptionDTO> { it.amount }.then(byName)),

    AMOUNT_ASC(compareBy<SubscriptionDTO> { it.amount }.then(byName))
}