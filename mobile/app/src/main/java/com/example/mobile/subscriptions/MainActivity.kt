package com.example.mobile.subscriptions

import android.graphics.Color
import android.os.Bundle
import androidx.activity.ComponentActivity
import androidx.activity.SystemBarStyle
import androidx.activity.compose.setContent
import androidx.activity.enableEdgeToEdge
import com.example.mobile.subscriptions.domain.session.SessionManager
import com.example.mobile.subscriptions.ui.activity.MainScreen
import com.example.mobile.subscriptions.ui.theme.SubscriptionsTheme
import org.koin.android.ext.android.inject

class MainActivity : ComponentActivity() {

    private val sessionManager: SessionManager by inject()

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        enableEdgeToEdge(
            statusBarStyle = SystemBarStyle.dark(Color.TRANSPARENT),
            navigationBarStyle = SystemBarStyle.dark(Color.TRANSPARENT)
        )

        setContent {
            SubscriptionsTheme {
                MainScreen(sessionState = sessionManager.state)
            }
        }
    }
}