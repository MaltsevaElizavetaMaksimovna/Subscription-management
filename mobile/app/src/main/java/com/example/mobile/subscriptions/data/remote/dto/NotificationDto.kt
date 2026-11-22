@file:Suppress("PropertyName")

package com.example.mobile.subscriptions.data.remote.dto

data class NotificationDto(
    val id: String,
    val user_id: String,
    val subscription_id: String? = null,
    val type: String,
    val title: String? = null,
    val amount: Double? = null,
    val previous_amount: Double? = null,
    val currency: String? = null,
    val cadence: String? = null,
    val event_date: String? = null,
    val card_last4: String? = null,
    val created_at: String,
    val is_read: Boolean
)

enum class NotificationTypeDto(override val value: String) : WireValue {
    NEW_FINDING("new_finding"),
    UPCOMING_CHARGE("upcoming_charge"),
    TRIAL_ENDING("trial_ending"),
    PRICE_INCREASED("price_increased"),
    MISSED_CHARGE("missed_charge"),
    REFUND("refund"),
    UNKNOWN("");

    companion object {
        fun from(value: String?) = wireEnum(value, UNKNOWN)
    }
}

val NotificationDto.notificationType get() = NotificationTypeDto.from(type)