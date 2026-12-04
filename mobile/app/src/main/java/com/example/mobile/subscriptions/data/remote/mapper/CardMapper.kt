package com.example.mobile.subscriptions.data.remote.mapper

import com.example.mobile.subscriptions.data.remote.dto.CardDto
import com.example.mobile.subscriptions.domain.model.BankCard

fun CardDto.toDomain(): BankCard = BankCard(
    id = id,
    last4 = card_number,
    isActive = is_active
)