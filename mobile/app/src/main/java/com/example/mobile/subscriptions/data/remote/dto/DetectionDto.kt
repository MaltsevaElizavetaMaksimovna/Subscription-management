@file:Suppress("PropertyName")

package com.example.mobile.subscriptions.data.remote.dto

/**
 * Запуск поиска подписок (раздел «Предстоит реализовать»).
 * status: queued / running / done / failed. finished_at и found — null, пока поиск не завершён.
 * found — число новых подписок в состоянии pending. error есть только у failed.
 */
data class DetectionRunDto(
    val run_id: String,
    val status: String,
    val started_at: String, // RFC 3339
    val finished_at: String? = null,
    val found: Int? = null,
    val error: String? = null
)

/** POST /detection/run. Тело необязательно: card_id — искать только по одной карте. Не чаще раза в минуту (429). */
data class DetectionRunRequest(
    val card_id: String? = null
)