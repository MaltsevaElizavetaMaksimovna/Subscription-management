package com.example.mobile.subscriptions.domain.model

import java.time.LocalDate

enum class DetailsAction {
    EDIT,
    HIDE,
    REJECT,

    UNHIDE
}

val SubscriptionDTO.hasDetails: Boolean
    get() = state == SubscriptionState.ACTIVE || state == SubscriptionState.HIDDEN

fun SubscriptionDTO.detectionExplanation(): String? =
    if (isManual) null else explanation.trim().takeIf { it.isNotEmpty() }

fun availableActions(subscription: SubscriptionDTO): List<DetailsAction> = when (subscription.state) {
    SubscriptionState.ACTIVE -> listOf(DetailsAction.EDIT, DetailsAction.HIDE, DetailsAction.REJECT)
    SubscriptionState.HIDDEN -> listOf(DetailsAction.UNHIDE, DetailsAction.EDIT)
    SubscriptionState.PENDING, SubscriptionState.REJECTED -> emptyList()
}

data class SubscriptionDetailsData(
    val subscription: SubscriptionDTO,
    val today: LocalDate,
    val alerts: List<SubscriptionAlert>,
    val nextCharge: NextCharge?,
    val priceSeries: PriceSeries?,
    val explanation: String?,
    val payments: List<PaymentEntry>,
    val actions: List<DetailsAction>
)

fun buildDetailsData(
    subscription: SubscriptionDTO,
    history: List<HistoryItem>,
    transactions: List<Transaction>,
    cardLast4ById: Map<String, String>,
    today: LocalDate
): SubscriptionDetailsData {
    val nextCharge = buildNextCharge(subscription, today)
    return SubscriptionDetailsData(
        subscription = subscription,
        today = today,
        alerts = buildAlerts(subscription, history, today),
        nextCharge = nextCharge,
        priceSeries = buildPriceSeries(subscription, history, nextCharge),
        explanation = subscription.detectionExplanation(),
        payments = buildPaymentTimeline(subscription, history, transactions, cardLast4ById, today),
        actions = availableActions(subscription)
    )
}