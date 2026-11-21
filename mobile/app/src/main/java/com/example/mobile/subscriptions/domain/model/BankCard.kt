package com.example.mobile.subscriptions.domain.model

const val DEFAULT_BANK_NAME = "Д-Банк"

enum class CardType {
    DEBIT,
    CREDIT,
    PREPAID
}

enum class PaymentSystem {
    VISA,
    MIR,
    MASTERCARD
}
data class BankCard(
    val id: String,
    val last4: String,
    val isActive: Boolean = true,
    val cardType: CardType = CardType.DEBIT,
    val paymentSystem: PaymentSystem = PaymentSystem.MIR,
    val bankName: String = DEFAULT_BANK_NAME,
    val name: String? = null
) {
    val title: String get() = name?.takeIf {
        it.isNotBlank()
    } ?: bankName
}