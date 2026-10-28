@file:Suppress("PropertyName")

package com.example.mobile.subscriptions.data.remote.dto

data class CardDto(
    val id: String,
    val card_number: String,
    val card_type: String,
    val payment_system: String,
    val bank_name: String,
    val card_name: String? = null,
    val is_default: Boolean,
    val is_active: Boolean,
    val is_synthetic: Boolean,
    val created_at: String,
    val is_linked: Boolean? = null,
    val linked_at: String? = null
)

/** POST /cards. Обязателен только card_number (ровно 4 цифры). Ручная карта привязана сразу, истории у неё нет. */
data class CreateCardRequest(
    val card_number: String,
    val card_type: String? = null,
    val payment_system: String? = null,
    val bank_name: String? = null,
    val card_name: String? = null,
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