package com.example.mobile.subscriptions.data.remote.mapper

import com.example.mobile.subscriptions.data.remote.dto.CardDto
import com.example.mobile.subscriptions.data.remote.dto.CardTypeDto
import com.example.mobile.subscriptions.data.remote.dto.CreateCardRequest
import com.example.mobile.subscriptions.data.remote.dto.PaymentSystemDto
import com.example.mobile.subscriptions.data.remote.dto.cardType
import com.example.mobile.subscriptions.data.remote.dto.paymentSystem
import com.example.mobile.subscriptions.domain.model.BankCard
import com.example.mobile.subscriptions.domain.model.CardType
import com.example.mobile.subscriptions.domain.model.NewCard
import com.example.mobile.subscriptions.domain.model.PaymentSystem

fun CardDto.toDomain(): BankCard = BankCard(
    id = id,
    last4 = card_number,
    isActive = is_active,
    cardType = cardType.toDomain(),
    paymentSystem = paymentSystem.toDomain(),
    bankName = bank_name,
    name = card_name
)

fun NewCard.toRequest(): CreateCardRequest = CreateCardRequest(
    card_number = last4,
    card_type = cardType.toDto().value,
    payment_system = paymentSystem.toDto().value,
    bank_name = bankName,
    card_name = name
)

fun CardTypeDto.toDomain(): CardType = when (this) {
    CardTypeDto.CREDIT -> CardType.CREDIT
    CardTypeDto.PREPAID -> CardType.PREPAID
    CardTypeDto.DEBIT, CardTypeDto.UNKNOWN -> CardType.DEBIT
}

fun PaymentSystemDto.toDomain(): PaymentSystem = when (this) {
    PaymentSystemDto.VISA -> PaymentSystem.VISA
    PaymentSystemDto.MASTERCARD -> PaymentSystem.MASTERCARD
    PaymentSystemDto.MIR, PaymentSystemDto.UNKNOWN -> PaymentSystem.MIR
}

fun CardType.toDto(): CardTypeDto = when (this) {
    CardType.DEBIT -> CardTypeDto.DEBIT
    CardType.CREDIT -> CardTypeDto.CREDIT
    CardType.PREPAID -> CardTypeDto.PREPAID
}

fun PaymentSystem.toDto(): PaymentSystemDto = when (this) {
    PaymentSystem.VISA -> PaymentSystemDto.VISA
    PaymentSystem.MIR -> PaymentSystemDto.MIR
    PaymentSystem.MASTERCARD -> PaymentSystemDto.MASTERCARD
}