package com.example.mobile.subscriptions.domain.model

import java.math.BigDecimal
import java.math.RoundingMode

const val DEFAULT_CURRENCY = "RUB"
fun Iterable<Double>.sumMoney(): Double =
    fold(BigDecimal.ZERO) { acc, value -> acc + BigDecimal.valueOf(value) }
        .setScale(2, RoundingMode.HALF_UP)
        .toDouble()