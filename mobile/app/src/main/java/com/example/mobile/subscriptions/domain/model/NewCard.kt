package com.example.mobile.subscriptions.domain.model

const val CARD_LAST4_LENGTH = 4

const val CARD_TEXT_MAX_LENGTH = 100

data class NewCard(
    val last4: String,
    val cardType: CardType = CardType.DEBIT,
    val paymentSystem: PaymentSystem = PaymentSystem.MIR,
    val bankName: String = DEFAULT_BANK_NAME,
    val name: String? = null
)