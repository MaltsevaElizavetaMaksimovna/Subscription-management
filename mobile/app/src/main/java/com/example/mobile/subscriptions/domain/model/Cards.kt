@file:Suppress("PropertyName")

package com.example.mobile.subscriptions.domain.model

import java.time.LocalDate

data class CardDTO(
    val id: String,
    val user_id: String,
    val card_number: String,

    val card_type: CardType,
    val payment_system: PaymentSystem,

    val bank_name: String,
    val card_name: String?,

    var is_default: Boolean,
    var is_active: Boolean,
    val is_synthetic: Boolean,

    val created_at: LocalDate,
    var updated_at: LocalDate
)

enum class CardType {
    DEBIT,
    CREDIT,
    UNKNOWN
}

enum class PaymentSystem {
    VISA,
    MIR,
    MASTERCARD,
    UNKNOWN
}