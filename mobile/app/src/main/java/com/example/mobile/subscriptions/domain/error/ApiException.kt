package com.example.mobile.subscriptions.domain.error

import okio.IOException

class ApiException(
    val code: String,
    message: String? = null,
    val details: Map<String, String> = emptyMap()
) : Exception(message)

fun Throwable.toUserMessage(): String = when (this) {
    is ApiException -> message?.takeIf { it.isNotBlank() } ?: "Не удалось выполнить действие"
    is IOException -> "Нет соединения с сервером"
    else -> "Что-то пошло не так"
}