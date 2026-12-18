@file:Suppress("PropertyName")

package com.example.mobile.subscriptions.data.remote.dto

import kotlinx.serialization.Serializable

@Serializable
data class ApiResponse<T>(
    val data: T? = null,
    val meta: ApiMeta? = null
)

@Serializable
data class ApiMeta(
    val request_id: String? = null
)

@Serializable
data class ApiErrorResponse(
    val error: ApiErrorBody,
    val meta: ApiMeta? = null
)

@Serializable
data class ApiErrorBody(
    val code: String,
    val message: String? = null,
    val details: Map<String, String>? = null
)

object ApiErrorCode {
    const val VALIDATION_ERROR = "VALIDATION_ERROR"
    const val UNAUTHORIZED = "UNAUTHORIZED"
    const val TOKEN_EXPIRED = "TOKEN_EXPIRED"
    const val INVALID_CREDENTIALS = "INVALID_CREDENTIALS"
    const val INVALID_REFRESH_TOKEN = "INVALID_REFRESH_TOKEN"
    const val SESSION_REVOKED = "SESSION_REVOKED"
    const val SESSION_EXPIRED = "SESSION_EXPIRED"
    const val FORBIDDEN = "FORBIDDEN"
    const val NOT_FOUND = "NOT_FOUND"
    const val CARD_NOT_FOUND = "CARD_NOT_FOUND"
    const val TRANSACTION_NOT_FOUND = "TRANSACTION_NOT_FOUND"
    const val SUBSCRIPTION_NOT_FOUND = "SUBSCRIPTION_NOT_FOUND"
    const val NOTIFICATION_NOT_FOUND = "NOTIFICATION_NOT_FOUND"
    const val METHOD_NOT_ALLOWED = "METHOD_NOT_ALLOWED"
    const val EMAIL_TAKEN = "EMAIL_TAKEN"
    const val SUBSCRIPTION_EXISTS = "SUBSCRIPTION_EXISTS"
    const val CONFLICT = "CONFLICT"
    const val INVALID_STATE_TRANSITION = "INVALID_STATE_TRANSITION"
    const val FILE_TOO_LARGE = "FILE_TOO_LARGE"
    const val UNSUPPORTED_FILE_TYPE = "UNSUPPORTED_FILE_TYPE"
    const val RATE_LIMITED = "RATE_LIMITED"
    const val INTERNAL = "INTERNAL"
    const val SERVICE_BUSY = "SERVICE_BUSY"

    val RELOGIN_REQUIRED = setOf(UNAUTHORIZED, SESSION_REVOKED, SESSION_EXPIRED, INVALID_REFRESH_TOKEN)
}