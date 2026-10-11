package com.example.mobile.subscriptions

import android.os.Bundle
import androidx.activity.ComponentActivity
import androidx.activity.compose.setContent
import androidx.activity.viewModels
import androidx.lifecycle.ViewModel
import androidx.lifecycle.ViewModelProvider
import androidx.lifecycle.lifecycleScope
import com.example.mobile.subscriptions.data.mock.MockSubscriptionRepository
import com.example.mobile.subscriptions.ui.activity.SubscriptionsScreen
import com.example.mobile.subscriptions.ui.theme.SubscriptionsTheme
import com.example.mobile.subscriptions.ui.viewmodel.MainViewModel
import kotlinx.coroutines.launch

class MainActivity : ComponentActivity() {
    private val viewModel: MainViewModel by viewModels {
        object : ViewModelProvider.Factory {
            override fun <T : ViewModel> create(modelClass: Class<T>): T {
                @Suppress("UNCHECKED_CAST")
                return MainViewModel(MockSubscriptionRepository()) as T
            }
        }
    }

    override fun onCreate(savedInstance: Bundle?) {
        super.onCreate(savedInstance)
        setContent {
            SubscriptionsTheme {
                SubscriptionsScreen(viewModel = viewModel)
            }
        }
    }
}