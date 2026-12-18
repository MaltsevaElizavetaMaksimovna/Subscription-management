package com.example.mobile.subscriptions

import android.app.Application
import com.example.mobile.subscriptions.di.networkModule
import com.example.mobile.subscriptions.di.viewModelModule
import com.example.mobile.subscriptions.domain.repository.NotificationRepository
import com.example.mobile.subscriptions.domain.repository.SubscriptionRepository
import com.example.mobile.subscriptions.domain.session.SessionManager
import com.example.mobile.subscriptions.domain.session.SessionState
import com.example.mobile.subscriptions.push.NotificationChannels
import com.example.mobile.subscriptions.push.PushRegistrar
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.SupervisorJob
import kotlinx.coroutines.launch
import org.koin.android.ext.android.inject
import org.koin.android.ext.koin.androidContext
import org.koin.core.context.startKoin

class App : Application() {
    private val appScope = CoroutineScope(SupervisorJob() + Dispatchers.Main.immediate)

    private val sessionManager: SessionManager by inject()
    private val subscriptionRepository: SubscriptionRepository by inject()
    private val notificationRepository: NotificationRepository by inject()
    private val pushRegistrar: PushRegistrar by inject()

    override fun onCreate() {
        super.onCreate()

        startKoin {
            androidContext(this@App)
            modules(listOf(networkModule, viewModelModule))
        }

        NotificationChannels.create(this)

        appScope.launch {
            sessionManager.state.collect { state ->
                when (state) {
                    is SessionState.Authenticated -> pushRegistrar.registerCurrentToken()
                    is SessionState.Unauthenticated -> {
                        subscriptionRepository.clear()
                        notificationRepository.clear()
                    }
                }
            }
        }
    }
}