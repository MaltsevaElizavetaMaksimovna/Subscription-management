@file:Suppress("PropertyName")

package com.example.mobile.subscriptions.data.remote.dto

data class SubscriptionDto(
    val id: String,
    val user_id: String,
    val merchant_name: String, // общий для всех пользователей, только для чтения
    val title: String? = null, // название для показа; если нет — использовать merchant_name
    val merchant_icon: String? = null, // URL; в JSON нет, если иконки нет
    val status: String, // paid / upcoming / trial / skipped — считает сервер на каждый запрос
    val state: String, // active / hidden / rejected / pending — решение пользователя, хранится
    val amount: Double, // типичная сумма списания
    val previous_amount: Double? = null, // в JSON нет, если цена не менялась
    val currency: String,
    val cadence: String, // weekly / monthly / yearly
    val confidence_score: Double, // 0–1, у ручной подписки всегда 1
    val next_expected_date: String,
    val first_seen_date: String,
    val last_seen_date: String,
    val card_last4: String, // пустая строка, если карта не задана
    val is_trial: Boolean,
    val is_manual: Boolean,
    val explanation: String, // обычный текст до 1000 символов, может быть пустым
    val previous_state: String? = null, // active / pending; только у hidden и rejected
    val history: List<HistoryItemDto>? = null
)

data class HistoryItemDto(
    val id: String,
    val subscription_id: String,
    val transaction_id: String? = null,
    val card_id: String? = null,
    val amount: Double,
    val currency: String,
    val charged_at: String, // YYYY-MM-DD
    val source: String // detected / manual / corrected
)

data class CreateSubscriptionRequest(
    val merchant_name: String,
    val amount: Double,
    val cadence: String,
    val next_expected_date: String,
    val title: String? = null, // до 255, не пустое
    val previous_amount: Double? = null,
    val currency: String? = null, // по умолчанию RUB
    val first_seen_date: String? = null,
    val last_seen_date: String? = null,
    val card_id: String? = null,
    val card_last4: String? = null, // при card_id подставится сам; если заданы оба, должны совпадать
    val is_trial: Boolean? = null,
    val explanation: String? = null,
    val state: String? = null // по умолчанию active
)

data class UpdateSubscriptionRequest(
    val title: String? = null,
    val amount: Double? = null,
    val cadence: String? = null,
    val next_expected_date: String? = null,
    val card_id: String? = null,
    val is_trial: Boolean? = null,
    val explanation: String? = null,
    val state: String? = null
)