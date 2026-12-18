package com.example.mobile.subscriptions.di

import com.example.mobile.subscriptions.data.local.NotificationStore
import com.example.mobile.subscriptions.data.mock.MockNotificationRepository
import com.example.mobile.subscriptions.data.mock.MockSubscriptionRepository
import com.example.mobile.subscriptions.data.repository.LocalNotificationRepository
import com.example.mobile.subscriptions.data.repository.RemoteAuthRepository
import com.example.mobile.subscriptions.data.repository.RemoteCardRepository
import com.example.mobile.subscriptions.data.repository.RemoteNotificationSettingsRepository
import com.example.mobile.subscriptions.data.repository.RemotePushTokenRepository
import com.example.mobile.subscriptions.data.repository.RemoteSubscriptionRepository
import com.example.mobile.subscriptions.data.session.DefaultSessionManager
import com.example.mobile.subscriptions.data.session.SharedPrefsSessionStorage
import com.example.mobile.subscriptions.domain.repository.AuthRepository
import com.example.mobile.subscriptions.domain.repository.CardRepository
import com.example.mobile.subscriptions.domain.repository.NotificationRepository
import com.example.mobile.subscriptions.domain.repository.NotificationSettingsRepository
import com.example.mobile.subscriptions.domain.repository.PushTokenRepository
import com.example.mobile.subscriptions.domain.repository.SubscriptionRepository
import com.example.mobile.subscriptions.domain.session.SessionManager
import com.example.mobile.subscriptions.domain.session.SessionStorage
import com.example.mobile.subscriptions.domain.time.AppClock
import com.example.mobile.subscriptions.domain.time.UtcClock
import com.example.mobile.subscriptions.push.PushRegistrar
import com.example.mobile.subscriptions.ui.viewmodel.CardsViewModel
import com.example.mobile.subscriptions.ui.viewmodel.FindingsViewModel
import com.example.mobile.subscriptions.ui.viewmodel.FormMode
import com.example.mobile.subscriptions.ui.viewmodel.HiddenViewModel
import com.example.mobile.subscriptions.ui.viewmodel.LoginViewModel
import com.example.mobile.subscriptions.ui.viewmodel.MainViewModel
import com.example.mobile.subscriptions.ui.viewmodel.MySubscriptionsViewModel
import com.example.mobile.subscriptions.ui.viewmodel.NotificationSettingsViewModel
import com.example.mobile.subscriptions.ui.viewmodel.NotificationsViewModel
import com.example.mobile.subscriptions.ui.viewmodel.ProfileViewModel
import com.example.mobile.subscriptions.ui.viewmodel.RegistrationViewModel
import com.example.mobile.subscriptions.ui.viewmodel.SubscriptionFormViewModel
import com.example.mobile.subscriptions.ui.viewmodel.SubscriptionDetailsViewModel
import kotlinx.coroutines.delay
import org.koin.android.ext.koin.androidContext
import org.koin.androidx.viewmodel.dsl.viewModel
import org.koin.dsl.module

val viewModelModule = module {
    single<AppClock> { UtcClock }

    single<SessionStorage> { SharedPrefsSessionStorage(androidContext()) }
    single<SessionManager> { DefaultSessionManager(storage = get(), refresher = get()) }

    single<AuthRepository> {
        RemoteAuthRepository(
            authApi = get(),
            accountApi = get(),
            pushTokens = get(),
            sessionManager = get()
        )
    }

    single { MockSubscriptionRepository(clock = get()) }
    single<SubscriptionRepository> { RemoteSubscriptionRepository(api = get()) }
    single<CardRepository> { RemoteCardRepository(api = get()) }
    single { NotificationStore(androidContext()) }
    single { LocalNotificationRepository(store = get(), sessionManager = get()) }
    single<NotificationRepository> { get<LocalNotificationRepository>() }
    single<NotificationSettingsRepository> { RemoteNotificationSettingsRepository(api = get()) }
    single<PushTokenRepository> { RemotePushTokenRepository(api = get()) }
    single { PushRegistrar(pushTokens = get(), sessionManager = get()) }

    viewModel {
        MainViewModel(get(), get())
    }

    viewModel {
        MySubscriptionsViewModel(get())
    }

    viewModel {
        LoginViewModel(get())
    }

    viewModel {
        RegistrationViewModel(get())
    }

    viewModel {
        ProfileViewModel(get(), get(), get())
    }

    viewModel { (mode: FormMode) ->
        SubscriptionFormViewModel(mode, get(), get(), get())
    }

    viewModel { (subscriptionId: String) ->
        SubscriptionDetailsViewModel(subscriptionId, get(), get(), get())
    }

    viewModel {
        FindingsViewModel(get())
    }

    viewModel {
        HiddenViewModel(get())
    }

    viewModel {
        CardsViewModel(get(), get())
    }

    viewModel {
        NotificationsViewModel(get(), get())
    }

    viewModel {
        NotificationSettingsViewModel(get())
    }
}