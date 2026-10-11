package com.example.mobile.subscriptions.ui.theme

import android.app.Activity
import android.os.Build
import androidx.compose.foundation.isSystemInDarkTheme
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.darkColorScheme
import androidx.compose.material3.dynamicDarkColorScheme
import androidx.compose.material3.dynamicLightColorScheme
import androidx.compose.material3.lightColorScheme
import androidx.compose.runtime.Composable
import androidx.compose.ui.platform.LocalContext

private val DarkColorScheme = darkColorScheme(
    primary = LegendaryYellowColor,
    onPrimary = MarkedTextColor,
    primaryContainer = LegendaryColorContainer,
    onPrimaryContainer = LegendaryYellowColor,

    secondary = ElementBackgroundColor,
    onSecondary = UnmarkedTextColor,

    tertiary = SuccessTextColor,
    onTertiary = NormalTextColor,
    tertiaryContainer = SuccessContainerBackgroundColor,
    onTertiaryContainer = SuccessTextColor,

    surface = ComponentBackgroundColor,
    onSurface = NormalTextColor,
    surfaceVariant = AppBackgroundColor,
    onSurfaceVariant = UnmarkedTextColor,

    error = WarningTextColor,
    onError = NormalTextColor,
    errorContainer = WarningContainerBackgroundColor,
    onErrorContainer = WarningTextColor,

    outline = ElementBackgroundColor,
    outlineVariant = SlidingWindowsBackgroundColor
)

//private val LightColorScheme = lightColorScheme(
//    primary = Purple40,
//    secondary = PurpleGrey40,
//    tertiary = Pink40
//
//    /* Other default colors to override
//    background = Color(0xFFFFFBFE),
//    surface = Color(0xFFFFFBFE),
//    onPrimary = Color.White,
//    onSecondary = Color.White,
//    onTertiary = Color.White,
//    onBackground = Color(0xFF1C1B1F),
//    onSurface = Color(0xFF1C1B1F),
//    */
//)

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