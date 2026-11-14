package com.example.mobile.subscriptions.ui.viewmodel

import com.example.mobile.subscriptions.R
import com.example.mobile.subscriptions.ui.util.UiMessage
import java.math.BigDecimal
import java.time.LocalDate

const val SUBSCRIPTION_NAME_MAX_LENGTH = 255

private const val AMOUNT_MAX_INTEGER_DIGITS = 10
private const val AMOUNT_MAX_DECIMALS = 2
private val AMOUNT_LIMIT = BigDecimal("10000000000")

fun validateSubscriptionName(name: String): UiMessage? {
    val trimmed = name.trim()
    return when {
        trimmed.isEmpty() -> UiMessage.Res(R.string.form_error_name_empty)
        trimmed.length > SUBSCRIPTION_NAME_MAX_LENGTH -> UiMessage.Res(R.string.form_error_name_too_long)
        else -> null
    }
}

fun validateAmount(text: String): UiMessage? {
    if (text.isBlank()) return UiMessage.Res(R.string.form_error_amount_empty)
    val value = parseAmount(text) ?: return UiMessage.Res(R.string.form_error_amount_invalid)
    return when {
        value.signum() <= 0 -> UiMessage.Res(R.string.form_error_amount_not_positive)
        value.stripTrailingZeros().scale() > AMOUNT_MAX_DECIMALS ->
            UiMessage.Res(R.string.form_error_amount_decimals)

        value >= AMOUNT_LIMIT -> UiMessage.Res(R.string.form_error_amount_too_large)
        else -> null
    }
}

fun validateNextDate(
    date: LocalDate?,
    today: LocalDate,
    unchangedFrom: LocalDate? = null
): UiMessage? = when {
    date == null -> UiMessage.Res(R.string.form_error_date_empty)
    date.isBefore(today) && date != unchangedFrom -> UiMessage.Res(R.string.form_error_date_past)
    else -> null
}

fun sanitizeAmountInput(input: String): String {
    val result = StringBuilder()
    var hasSeparator = false
    var integerDigits = 0
    var decimalDigits = 0
    for (ch in input) {
        if (ch in '0'..'9') {
            if (hasSeparator) {
                if (decimalDigits < AMOUNT_MAX_DECIMALS) {
                    result.append(ch)
                    decimalDigits++
                }
            } else if (integerDigits < AMOUNT_MAX_INTEGER_DIGITS) {
                result.append(ch)
                integerDigits++
            }
        } else if ((ch == ',' || ch == '.') && !hasSeparator && integerDigits > 0) {
            result.append(',')
            hasSeparator = true
        }
    }
    return result.toString()
}

fun parseAmount(text: String): BigDecimal? = text.trim().replace(',', '.').toBigDecimalOrNull()

fun formatAmountInput(amount: Double): String =
    BigDecimal.valueOf(amount).stripTrailingZeros().toPlainString().replace('.', ',')
