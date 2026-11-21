package com.example.mobile.subscriptions.ui.components.Cards

import androidx.annotation.StringRes
import com.example.mobile.subscriptions.R
import com.example.mobile.subscriptions.domain.model.CardType
import com.example.mobile.subscriptions.domain.model.PaymentSystem

@StringRes
fun CardType.labelRes(): Int = when (this) {
    CardType.DEBIT -> R.string.card_type_debit
    CardType.CREDIT -> R.string.card_type_credit
    CardType.PREPAID -> R.string.card_type_prepaid
}

@StringRes
fun PaymentSystem.labelRes(): Int = when (this) {
    PaymentSystem.VISA -> R.string.payment_system_visa
    PaymentSystem.MASTERCARD -> R.string.payment_system_mastercard
    PaymentSystem.MIR -> R.string.payment_system_mir
}