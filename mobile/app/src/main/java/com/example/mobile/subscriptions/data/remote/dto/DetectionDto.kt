@file:Suppress("PropertyName")

package com.example.mobile.subscriptions.data.remote.dto

data class DetectionRunDto(
    val run_id: String,
    val status: String,
    val started_at: String,
    val finished_at: String? = null,
    val found: Int? = null,
    val error: String? = null
)

data class DetectionRunRequest(
    val card_id: String? = null
)