package com.example.mobile.subscriptions.ui.util

import androidx.compose.runtime.Composable
import androidx.compose.runtime.remember
import androidx.compose.ui.platform.LocalContext

@Composable
fun rememberAppVersion(): String {
    val context = LocalContext.current
    return remember(context) {
        @Suppress("DEPRECATION")
        val info = runCatching {
            context.packageManager.getPackageInfo(context.packageName, 0)
        }.getOrNull()
        info?.versionName.orEmpty()
    }
}