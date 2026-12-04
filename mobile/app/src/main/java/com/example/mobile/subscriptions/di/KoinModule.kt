package com.example.mobile.subscriptions.di

import com.example.mobile.subscriptions.data.mock.MockAuthRepository
import com.example.mobile.subscriptions.data.mock.MockCardRepository
import com.example.mobile.subscriptions.data.mock.MockNotificationRepository
import com.example.mobile.subscriptions.data.mock.MockSubscriptionRepository
import com.example.mobile.subscriptions.data.repository.RemoteAuthRepository
import com.example.mobile.subscriptions.data.session.DefaultSessionManager
import com.example.mobile.subscriptions.data.session.SharedPrefsSessionStorage
import com.example.mobile.subscriptions.domain.repository.AuthRepository
import com.example.mobile.subscriptions.domain.repository.CardRepository
import com.example.mobile.subscriptions.domain.repository.NotificationRepository
import com.example.mobile.subscriptions.domain.repository.SubscriptionRepository
import com.example.mobile.subscriptions.domain.session.SessionManager
import com.example.mobile.subscriptions.domain.session.SessionStorage
import com.example.mobile.subscriptions.domain.time.AppClock
import com.example.mobile.subscriptions.domain.time.UtcClock
import com.example.mobile.subscriptions.ui.viewmodel.CardsViewModel
import com.example.mobile.subscriptions.ui.viewmodel.FindingsViewModel
import com.example.mobile.subscriptions.ui.viewmodel.FormMode
import com.example.mobile.subscriptions.ui.viewmodel.HiddenViewModel
import com.example.mobile.subscriptions.ui.viewmodel.LoginViewModel
import com.example.mobile.subscriptions.ui.viewmodel.MainViewModel
import com.example.mobile.subscriptions.ui.viewmodel.MySubscriptionsViewModel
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
        RemoteAuthRepository(authApi = get(), accountApi = get(), sessionManager = get())
    }

    single { MockSubscriptionRepository(clock = get()) }
    single<SubscriptionRepository> { get<MockSubscriptionRepository>() }
    single<CardRepository> {
        MockCardRepository(subscriptions = get(), simulateLatency = { delay(400) })
    }
    single<NotificationRepository> { MockNotificationRepository(get()) }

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
}