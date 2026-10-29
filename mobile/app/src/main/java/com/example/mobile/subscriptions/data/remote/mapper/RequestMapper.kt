package com.example.mobile.subscriptions.data.remote.mapper

import com.example.mobile.subscriptions.data.remote.dto.CreateSubscriptionRequest
import com.example.mobile.subscriptions.data.remote.dto.UpdateSubscriptionRequest
import com.example.mobile.subscriptions.domain.model.NewSubscription
import com.example.mobile.subscriptions.domain.model.SubscriptionDTO

fun NewSubscription.toRequest(): CreateSubscriptionRequest = CreateSubscriptionRequest(
    merchant_name = merchantName,
    amount = amount,
    cadence = cadence.toDto().value,
    next_expected_date = nextExpectedDate.toString(),
    title = title?.takeIf { it.isNotBlank() },
    currency = currency,
    first_seen_date = firstSeenDate?.toString(),
    last_seen_date = lastSeenDate?.toString(),
    card_id = cardId,
    is_trial = isTrial,
    explanation = explanation?.takeIf { it.isNotBlank() }
)

fun SubscriptionDTO.toUpdateRequest(original: SubscriptionDTO): UpdateSubscriptionRequest? {
    val request = UpdateSubscriptionRequest(
        title = merchant_name.takeIf { it != original.merchant_name },
        amount = amount.takeIf { it != original.amount },
        cadence = cadence.takeIf { it != original.cadence }?.toDto()?.value,
        next_expected_date = next_expected_date.takeIf { it != original.next_expected_date }?.toString(),
        card_id = cardUuid.takeIf { it != original.cardUuid },
        is_trial = isTrial.takeIf { it != original.isTrial },
        explanation = explanation.takeIf { it != original.explanation }
    )
    return request.takeIf { it != UpdateSubscriptionRequest() }
}
