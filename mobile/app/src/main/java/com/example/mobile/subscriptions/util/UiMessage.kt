package com.example.mobile.subscriptions.ui.util

import androidx.annotation.StringRes
import androidx.compose.runtime.Composable
import androidx.compose.ui.res.stringResource

sealed interface UiMessage {
    data class Res(@StringRes val id: Int) : UiMessage
    data class Raw(val text: String) : UiMessage
}

@Composable
fun UiMessage.asString(): String = when (this) {
    is UiMessage.Res -> stringResource(id)
    is UiMessage.Raw -> text
}