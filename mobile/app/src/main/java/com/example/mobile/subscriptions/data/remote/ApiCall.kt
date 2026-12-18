package com.example.mobile.subscriptions.data.remote

import com.example.mobile.subscriptions.data.remote.dto.ApiErrorCode
import com.example.mobile.subscriptions.data.remote.dto.ApiErrorResponse
import com.example.mobile.subscriptions.data.remote.dto.ApiResponse
import com.example.mobile.subscriptions.domain.error.ApiException
import kotlinx.coroutines.CancellationException
import kotlinx.serialization.decodeFromString
import retrofit2.HttpException

suspend fun <T> safeCall(block: suspend () -> T): T =
    try {
        block()
    } catch (e: CancellationException) {
        throw e
    } catch (e: HttpException) {
        throw e.toApiException()
    }

fun <T> ApiResponse<T>.requireData(): T =
    data ?: throw ApiException(ApiErrorCode.INTERNAL, "Пустой ответ сервера")

private fun HttpException.toApiException(): ApiException {
    val raw = runCatching { response()?.errorBody()?.string() }.getOrNull()
    val body = raw
        ?.let { text -> runCatching { NetworkJson.decodeFromString<ApiErrorResponse>(text) }.getOrNull() }
        ?.error

    return ApiException(
        code = body?.code ?: fallbackCode(code()),
        message = body?.message ?: fallbackMessage(code()),
        details = body?.details.orEmpty()
    )
}

private fun fallbackMessage(httpStatus: Int): String = when {
    httpStatus >= 500 -> "Сервер временно недоступен (HTTP $httpStatus)"
    else -> "Не удалось выполнить действие (HTTP $httpStatus)"
}

private fun fallbackCode(httpStatus: Int): String = when (httpStatus) {
    401 -> ApiErrorCode.UNAUTHORIZED
    403 -> ApiErrorCode.FORBIDDEN
    404 -> ApiErrorCode.NOT_FOUND
    405 -> ApiErrorCode.METHOD_NOT_ALLOWED
    429 -> ApiErrorCode.RATE_LIMITED
    503 -> ApiErrorCode.SERVICE_BUSY
    else -> ApiErrorCode.INTERNAL
}