@file:Suppress("PropertyName")

package com.example.mobile.subscriptions.data.remote.dto

data class GenerateCardsRequest(
    val count: Int? = null,
    val seed: Long? = null
)

data class GenerateCardsResponse(
    val seed: Long,
    val cards: List<CardDto>
)

data class GenerateHistoryRequest(
    val months: Int? = null,
    val from: String? = null,
    val to: String? = null,
    val scenarios: List<String>? = null,
    val card_ids: List<String>? = null,
    val seed: Long? = null
)

data class GenerateHistoryResponse(
    val seed: Long,
    val from: String,
    val to: String,
    val cards_used: List<String>,
    val cards_created: List<String>,
    val transactions_created: Int,
    val scenarios: List<SyntheticScenarioResultDto>,
    val skipped: List<String>
)

data class GenerateSubscriptionRequest(
    val scenario: String? = null,
    val cadence: String? = null,
    val merchant_name: String? = null,
    val amount: Double? = null,
    val card_id: String? = null,
    val from: String? = null,
    val to: String? = null,
    val seed: Long? = null
)

data class GenerateSubscriptionResponse(
    val seed: Long,
    val from: String,
    val to: String,
    val card_id: String? = null,
    val cards_created: List<String>,
    val transactions_created: Int,
    val scenario: SyntheticScenarioResultDto
)

data class SyntheticScenarioResultDto(
    val scenario: String,
    val description: String? = null,
    val merchant: String? = null,
    val card_id: String? = null,
    val transactions: Int? = null,
    val subscription: SyntheticSubscriptionDto? = null
)

data class SyntheticSubscriptionDto(
    val expected: Boolean,
    val cadence: String? = null,
    val amount: String? = null,
    val first_charge_date: String? = null,
    val last_charge_date: String? = null,
    val payments: Int? = null
)

data class SyntheticScenariosResponse(
    val aliases: Map<String, List<String>>,
    val scenarios: List<SyntheticScenarioInfoDto>
)

data class SyntheticScenarioInfoDto(
    val kind: String,
    val description: String? = null,
    val subscription: Boolean,
    val cadence: String? = null
)

data class SyntheticResetResponse(
    val deleted_cards: Int,
    val deleted_transactions: Int
)