package com.example.mobile.subscriptions.di

import com.example.mobile.subscriptions.data.mock.MockSubscriptionRepository
import com.example.mobile.subscriptions.domain.repository.SubscriptionRepository
import com.example.mobile.subscriptions.ui.viewmodel.MainViewModel
import com.example.mobile.subscriptions.ui.viewmodel.MySubscriptionsViewModel
import org.koin.androidx.viewmodel.dsl.viewModel
import org.koin.dsl.module

val viewModelModule = module {
    single<SubscriptionRepository> { MockSubscriptionRepository() }

    viewModel {
        MainViewModel(get())
    }

    viewModel {
        MySubscriptionsViewModel(get())
    }
}