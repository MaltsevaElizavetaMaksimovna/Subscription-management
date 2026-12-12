package com.example.mobile.subscriptions.data.remote

import com.example.mobile.subscriptions.data.remote.dto.ApiErrorCode
import com.example.mobile.subscriptions.data.remote.dto.ApiErrorResponse
import com.example.mobile.subscriptions.domain.session.RefreshResult
import com.example.mobile.subscriptions.domain.session.SessionManager
import kotlinx.coroutines.runBlocking
import kotlinx.serialization.decodeFromString
import kotlinx.serialization.json.Json
import okhttp3.Authenticator
import okhttp3.Interceptor
import okhttp3.MediaType.Companion.toMediaType
import okhttp3.OkHttpClient
import okhttp3.Request
import okhttp3.Response
import okhttp3.Route
import okhttp3.logging.HttpLoggingInterceptor
import retrofit2.Retrofit
import retrofit2.converter.kotlinx.serialization.asConverterFactory
import java.util.concurrent.TimeUnit

object ApiConfig {
    const val BASE_URL = "https://132.243.219.109/api/v1/"
}

val NetworkJson: Json = Json {
    ignoreUnknownKeys = true
}

object NetworkFactory {
    fun client(
        isDebug: Boolean,
        authInterceptor: Interceptor? = null,
        authenticator: Authenticator? = null
    ): OkHttpClient {
        val builder = OkHttpClient.Builder()
            .connectTimeout(15, TimeUnit.SECONDS)
            .readTimeout(30, TimeUnit.SECONDS)
            .writeTimeout(30, TimeUnit.SECONDS)

        if (authInterceptor != null) builder.addInterceptor(authInterceptor)
        if (authenticator != null) builder.authenticator(authenticator)

        if (isDebug) {
            builder.addInterceptor(
                HttpLoggingInterceptor().apply {
                    level = HttpLoggingInterceptor.Level.BASIC
                    redactHeader("Authorization")
                }
            )
        }
        return builder.build()
    }

    fun retrofit(client: OkHttpClient): Retrofit = Retrofit.Builder()
        .baseUrl(ApiConfig.BASE_URL)
        .client(client)
        .addConverterFactory(NetworkJson.asConverterFactory("application/json".toMediaType()))
        .build()
}

class AuthInterceptor(private val sessionManager: SessionManager) : Interceptor {

    override fun intercept(chain: Interceptor.Chain): Response {
        val token = sessionManager.accessToken()
        val request = if (token == null) {
            chain.request()
        } else {
            chain.request().newBuilder()
                .header("Authorization", "Bearer $token")
                .build()
        }
        return chain.proceed(request)
    }
}

class TokenAuthenticator(private val sessionManager: SessionManager) : Authenticator {
    override fun authenticate(route: Route?, response: Response): Request? {
        if (response.priorResponse != null) return null

        val code = response.errorCode() ?: return null

        if (code == ApiErrorCode.TOKEN_EXPIRED) {
            val failedToken = response.request.header("Authorization")?.removePrefix("Bearer ")
            return when (val result = runBlocking { sessionManager.refresh(failedToken) }) {
                is RefreshResult.Success -> response.request.newBuilder()
                    .header("Authorization", "Bearer ${result.accessToken}")
                    .build()

                RefreshResult.SessionEnded, is RefreshResult.Failed -> null
            }
        }

        if (code in ApiErrorCode.RELOGIN_REQUIRED) sessionManager.logout()
        return null
    }
}

private const val PEEK_LIMIT = 64L * 1024

private fun Response.errorCode(): String? = runCatching {
    NetworkJson.decodeFromString<ApiErrorResponse>(peekBody(PEEK_LIMIT).string()).error.code
}.getOrNull()