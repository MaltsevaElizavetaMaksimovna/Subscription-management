package com.example.mobile.subscriptions.util

import java.math.BigDecimal
import java.math.RoundingMode
import java.text.DecimalFormat
import java.text.DecimalFormatSymbols
import java.util.Locale

private const val NBSP = '\u00A0'

fun currencySymbol(code: String): String = when (code.uppercase()) {
    "RUB" -> "₽"
    "USD" -> "$"
    "EUR" -> "€"
    "GBP" -> "£"
    "KZT" -> "₸"
    "CNY" -> "¥"
    "TRY" -> "₺"
    "INR" -> "₹"
    else -> code.uppercase()
}


fun formatMoney(amount: Double, currency: String = "RUB"): String {
    val value = BigDecimal.valueOf(amount).setScale(2, RoundingMode.HALF_UP)
    val isWhole = value.stripTrailingZeros().scale() <= 0
    val symbols = DecimalFormatSymbols(Locale.forLanguageTag("ru-RU")).apply {
        groupingSeparator = NBSP
        decimalSeparator = ','
    }
    val number = DecimalFormat(if (isWhole) "#,##0" else "#,##0.00", symbols).format(value)
    return "$number$NBSP${currencySymbol(currency)}"
}

fun merchantInitials(name: String): String {
    val words = name.trim().split(Regex("\\s+")).filter { it.isNotEmpty() }
    if (words.isEmpty()) return "?"

    val result = if (words.size >= 2) {
        "${words[0].first()}${words[1].first()}"
    } else {
        val word = words[0]
        val secondUpper = word.drop(1).firstOrNull { it.isUpperCase() }
        when {
            secondUpper != null -> "${word.first()}$secondUpper"
            word.length > 1 && !word.last().isLetterOrDigit() -> "${word.first()}${word.last()}"
            else -> word.take(2)
        }
    }
    return result.uppercase()
}