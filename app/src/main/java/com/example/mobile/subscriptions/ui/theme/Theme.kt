package com.example.mobile.subscriptions.ui.theme

import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.darkColorScheme
import androidx.compose.runtime.Composable

private val DarkColorScheme = darkColorScheme(
    primary = LegendaryYellowColor,
    onPrimary = MarkedTextColor,
    primaryContainer = LegendaryColorContainer,
    onPrimaryContainer = LegendaryYellowColor,

    secondary = ElementBackgroundColor,
    onSecondary = UnmarkedTextColor,
    secondaryContainer = ElementBackgroundColor,
    onSecondaryContainer = NormalTextColor,

    tertiary = SuccessTextColor,
    onTertiary = NormalTextColor,
    tertiaryContainer = SuccessContainerBackgroundColor,
    onTertiaryContainer = SuccessTextColor,

    background = AppBackgroundColor,
    onBackground = NormalTextColor,

    surface = ComponentBackgroundColor,
    onSurface = NormalTextColor,
    surfaceVariant = ElementBackgroundColor,
    onSurfaceVariant = UnmarkedTextColor,
    surfaceContainer = ComponentBackgroundColor,
    surfaceContainerHigh = ElementBackgroundColor,

    error = WarningTextColor,
    onError = NormalTextColor,
    errorContainer = WarningContainerBackgroundColor,
    onErrorContainer = WarningTextColor,

    outline = ElementBackgroundColor,
    outlineVariant = SlidingWindowsBackgroundColor
)

@Composable
fun SubscriptionsTheme(
    content: @Composable () -> Unit
) {
    MaterialTheme(
        colorScheme = DarkColorScheme,
        typography = Typography,
        content = content
    )
}