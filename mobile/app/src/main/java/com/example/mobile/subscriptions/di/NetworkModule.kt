package com.example.mobile.subscriptions.di

import android.content.Context
import android.content.pm.ApplicationInfo
import com.example.mobile.subscriptions.data.remote.AuthInterceptor
import com.example.mobile.subscriptions.data.remote.NetworkFactory
import com.example.mobile.subscriptions.data.remote.TokenAuthenticator
import com.example.mobile.subscriptions.data.remote.api.AccountApi
import com.example.mobile.subscriptions.data.remote.api.AuthApi
import com.example.mobile.subscriptions.data.remote.api.CardApi
import com.example.mobile.subscriptions.data.remote.api.DeviceApi
import com.example.mobile.subscriptions.data.remote.api.NotificationSettingsApi
import com.example.mobile.subscriptions.data.remote.api.SubscriptionApi
import com.example.mobile.subscriptions.data.session.RemoteSessionRefresher
import com.example.mobile.subscriptions.domain.session.SessionRefresher
import okhttp3.OkHttpClient
import org.koin.android.ext.koin.androidContext
import org.koin.core.qualifier.named
import org.koin.dsl.module

// Два клиента нужны, чтобы обновление токена не шло через Authenticator и не могло зациклиться:
//  - plain: без токена (вход, регистрация, refresh)
//  - authorized: с токеном и автоматическим обновлением при TOKEN_EXPIRED
private val PlainClient = named("plain")
private val AuthorizedClient = named("authorized")

val networkModule = module {

    single<OkHttpClient>(PlainClient) {
        NetworkFactory.client(isDebug = androidContext().isDebuggable())
    }

    single<OkHttpClient>(AuthorizedClient) {
        NetworkFactory.client(
            isDebug = androidContext().isDebuggable(),
            authInterceptor = AuthInterceptor(get()),
            authenticator = TokenAuthenticator(get())
        )
    }

    single<AuthApi> {
        NetworkFactory.retrofit(get<OkHttpClient>(PlainClient)).create(AuthApi::class.java)
    }

    single<AccountApi> {
        NetworkFactory.retrofit(get<OkHttpClient>(AuthorizedClient)).create(AccountApi::class.java)
    }

    single<CardApi> {
        NetworkFactory.retrofit(get<OkHttpClient>(AuthorizedClient)).create(CardApi::class.java)
    }

    single<SubscriptionApi> {
        NetworkFactory.retrofit(get<OkHttpClient>(AuthorizedClient)).create(SubscriptionApi::class.java)
    }

    single<SessionRefresher> { RemoteSessionRefresher(authApi = get()) }

    single<DeviceApi> {
        NetworkFactory.retrofit(get<OkHttpClient>(AuthorizedClient)).create(DeviceApi::class.java)
    }

    single<NotificationSettingsApi> {
        NetworkFactory.retrofit(get<OkHttpClient>(AuthorizedClient)).create(NotificationSettingsApi::class.java)
    }
}

private fun Context.isDebuggable(): Boolean =
    (applicationInfo.flags and ApplicationInfo.FLAG_DEBUGGABLE) != 0