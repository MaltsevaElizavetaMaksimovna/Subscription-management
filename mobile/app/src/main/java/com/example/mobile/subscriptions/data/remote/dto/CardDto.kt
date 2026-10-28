@file:Suppress("PropertyName")

package com.example.mobile.subscriptions.data.remote.dto

/**
 * Карта. card_number — всегда ровно 4 последние цифры (полный номер сервер не принимает).
 * is_linked и linked_at сейчас в ответе нет (раздел «Предстоит реализовать»): отсутствие is_linked = карта привязана.
 */
data class CardDto(
    val id: String,
    val card_number: String,
    val card_type: String, // debit / credit / prepaid, см. CardTypeDto
    val payment_system: String, // visa / mastercard / mir, см. PaymentSystemDto
    val bank_name: String,
    val card_name: String? = null,
    val is_default: Boolean,
    val is_active: Boolean,
    val is_synthetic: Boolean,
    val created_at: String, // RFC 3339
    val is_linked: Boolean? = null,
    val linked_at: String? = null
)

/** POST /cards. Обязателен только card_number (ровно 4 цифры). Ручная карта привязана сразу, истории у неё нет. */
data class CreateCardRequest(
    val card_number: String,
    val card_type: String? = null, // по умолчанию debit
    val payment_system: String? = null, // по умолчанию mir
    val bank_name: String? = null, // до 100, по умолчанию «Т-Банк»
    val card_name: String? = null, // до 100, не пустое
    val is_default: Boolean? = null
)

/** PATCH /cards/{id}. Нужно хотя бы одно поле. Очистить название нельзя. */
data class UpdateCardRequest(
    val card_name: String? = null,
    val card_type: String? = null,
    val is_active: Boolean? = null
)

/** POST /cards/{id}/link (раздел «Предстоит реализовать»). */
data class LinkCardResponse(
    val card: CardDto,
    val detection: DetectionRunDto
)

/** DELETE /cards/{id} после реализации: 200 с числом удалённых подписок (раньше было 204). */
data class DeleteCardResponse(
    val deleted_subscriptions: Int
)