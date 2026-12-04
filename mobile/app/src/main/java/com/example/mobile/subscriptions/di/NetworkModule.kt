package com.example.mobile.subscriptions.di

import android.content.Context
import android.content.pm.ApplicationInfo
import com.example.mobile.subscriptions.data.remote.AuthInterceptor
import com.example.mobile.subscriptions.data.remote.NetworkFactory
import com.example.mobile.subscriptions.data.remote.TokenAuthenticator
import com.example.mobile.subscriptions.data.remote.api.AccountApi
import com.example.mobile.subscriptions.data.remote.api.AuthApi
import com.example.mobile.subscriptions.data.session.RemoteSessionRefresher
import com.example.mobile.subscriptions.domain.session.SessionRefresher
import okhttp3.OkHttpClient
import org.koin.android.ext.koin.androidContext
import org.koin.core.qualifier.named
import org.koin.dsl.module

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

    single<SessionRefresher> { RemoteSessionRefresher(authApi = get()) }
}

private fun Context.isDebuggable(): Boolean =
    (applicationInfo.flags and ApplicationInfo.FLAG_DEBUGGABLE) != 0