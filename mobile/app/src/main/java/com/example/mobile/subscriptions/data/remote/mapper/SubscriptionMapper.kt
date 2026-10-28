package com.example.mobile.subscriptions.data.remote.mapper

import com.example.mobile.subscriptions.data.remote.dto.CadenceDto
import com.example.mobile.subscriptions.data.remote.dto.SubscriptionDto
import com.example.mobile.subscriptions.data.remote.dto.SubscriptionStateDto
import com.example.mobile.subscriptions.data.remote.dto.SubscriptionStatusDto
import com.example.mobile.subscriptions.data.remote.dto.cadenceType
import com.example.mobile.subscriptions.data.remote.dto.displayTitle
import com.example.mobile.subscriptions.data.remote.dto.stateType
import com.example.mobile.subscriptions.data.remote.dto.statusType
import com.example.mobile.subscriptions.data.remote.dto.toLocalDate
import com.example.mobile.subscriptions.domain.model.Cadence
import com.example.mobile.subscriptions.domain.model.SubscriptionDTO
import com.example.mobile.subscriptions.domain.model.SubscriptionStatus

fun SubscriptionDto.toUi(): SubscriptionDTO = SubscriptionDTO(
    id = id,
    user_id = user_id,

    merchant_name = displayTitle,
    merchant_icon = merchant_icon,
    title = title,
    status = uiStatus(),
    amount = amount,

    previous_amount = previous_amount,
    currency = currency,
    cadence = cadenceType.toUi(),
    confidence_score = confidence_score,
    next_expected_date = next_expected_date.toLocalDate(),
    first_seen_date = first_seen_date.toLocalDate(),
    last_seen_date = last_seen_date.toLocalDate(),

    card_id = card_last4,
    isTrial = is_trial,
    explanation = explanation
)

fun List<SubscriptionDto>.toUi(): List<SubscriptionDTO> = map { it.toUi() }

fun SubscriptionDto.uiStatus(): SubscriptionStatus = when (stateType) {
    SubscriptionStateDto.PENDING -> SubscriptionStatus.SUGGESTED
    SubscriptionStateDto.REJECTED -> SubscriptionStatus.REJECTED
    SubscriptionStateDto.HIDDEN, SubscriptionStateDto.UNKNOWN -> SubscriptionStatus.HIDDEN
    SubscriptionStateDto.ACTIVE -> when (statusType) {
        SubscriptionStatusDto.PAID -> SubscriptionStatus.PAID
        SubscriptionStatusDto.TRIAL -> SubscriptionStatus.TRIAL
        SubscriptionStatusDto.SKIPPED -> SubscriptionStatus.SKIPPED
        SubscriptionStatusDto.UPCOMING, SubscriptionStatusDto.UNKNOWN -> SubscriptionStatus.UPCOMING
    }
}

fun CadenceDto.toUi(): Cadence = when (this) {
    CadenceDto.WEEKLY -> Cadence.WEEKLY
    CadenceDto.YEARLY -> Cadence.YEARLY
    CadenceDto.MONTHLY, CadenceDto.UNKNOWN -> Cadence.MONTHLY
}