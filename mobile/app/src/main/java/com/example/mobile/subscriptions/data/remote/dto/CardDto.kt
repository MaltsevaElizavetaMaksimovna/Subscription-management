@file:Suppress("PropertyName")

package com.example.mobile.subscriptions.data.remote.dto

import kotlinx.serialization.Serializable

@Serializable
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

@Serializable
data class CreateCardRequest(
    val card_number: String,
    val card_type: String? = null,
    val payment_system: String? = null,
    val bank_name: String? = null,
    val card_name: String? = null,
    val is_default: Boolean? = null
)

@Serializable
data class UpdateCardRequest(
    val card_name: String? = null,
    val card_type: String? = null,
    val is_active: Boolean? = null
)

@Serializable
data class LinkCardResponse(
    val card: CardDto,
    val detection: DetectionRunDto? = null
)

@Serializable
data class DeleteCardResponse(
    val deleted_subscriptions: Int
)