package com.example.mobile.subscriptions.ui.activity

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.AutoAwesome
import androidx.compose.material.icons.filled.CreditCard
import androidx.compose.material.icons.filled.Info
import androidx.compose.material.icons.filled.Notifications
import androidx.compose.material.icons.filled.VisibilityOff
import androidx.compose.material3.Card
import androidx.compose.material3.CardDefaults
import androidx.compose.material3.HorizontalDivider
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.tooling.preview.Preview
import androidx.compose.ui.unit.dp
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import com.example.mobile.subscriptions.R
import com.example.mobile.subscriptions.ui.components.Profile.ProfileHeaderCard
import com.example.mobile.subscriptions.ui.components.Profile.ProfileMenuRow
import com.example.mobile.subscriptions.ui.components.Profile.ProfileTopBar
import com.example.mobile.subscriptions.ui.theme.SubscriptionsTheme
import com.example.mobile.subscriptions.ui.util.rememberAppVersion
import com.example.mobile.subscriptions.ui.viewmodel.ProfileViewModel
import org.koin.androidx.compose.koinViewModel

@Composable
fun ProfileScreen(
    modifier: Modifier = Modifier,
    onBackClick: () -> Unit = {},
    onCardsClick: () -> Unit = {},
    onNotificationsSettingsClick: () -> Unit = {},
    onHiddenClick: () -> Unit = {},
    onRulesClick: () -> Unit = {},
    onAboutClick: () -> Unit = {},
    viewModel: ProfileViewModel = koinViewModel()
) {
    val isLoggingOut by viewModel.isLoggingOut.collectAsStateWithLifecycle()
    val hiddenCount by viewModel.hiddenCount.collectAsStateWithLifecycle()

    ProfileContent(
        title = viewModel.title,
        subtitle = viewModel.subtitle,
        appVersion = rememberAppVersion(),
        hiddenCount = hiddenCount,
        isLoggingOut = isLoggingOut,
        onBackClick = onBackClick,
        onLogoutClick = viewModel::logout,
        onCardsClick = onCardsClick,
        onNotificationsSettingsClick = onNotificationsSettingsClick,
        onHiddenClick = onHiddenClick,
        onRulesClick = onRulesClick,
        onAboutClick = onAboutClick,
        modifier = modifier
    )
}

@Composable
private fun ProfileContent(
    title: String,
    subtitle: String?,
    appVersion: String,
    hiddenCount: Int,
    isLoggingOut: Boolean,
    onBackClick: () -> Unit,
    onLogoutClick: () -> Unit,
    onCardsClick: () -> Unit,
    onNotificationsSettingsClick: () -> Unit,
    onHiddenClick: () -> Unit,
    onRulesClick: () -> Unit,
    onAboutClick: () -> Unit,
    modifier: Modifier = Modifier
) {
    Column(modifier = modifier.fillMaxSize()) {
        ProfileTopBar(
            onBackClick = onBackClick,
            onLogoutClick = onLogoutClick,
            logoutEnabled = !isLoggingOut
        )

        Column(
            modifier = Modifier
                .fillMaxSize()
                .verticalScroll(rememberScrollState())
                .padding(horizontal = 16.dp, vertical = 8.dp),
            verticalArrangement = Arrangement.spacedBy(16.dp)
        ) {
            ProfileHeaderCard(name = title, subtitle = subtitle)

            Column(verticalArrangement = Arrangement.spacedBy(8.dp)) {
                SectionTitle(text = stringResource(R.string.profile_section_params))

                Card(
                    shape = RoundedCornerShape(16.dp),
                    colors = CardDefaults.cardColors(
                        containerColor = MaterialTheme.colorScheme.surface
                    )
                ) {
                    ProfileMenuRow(
                        icon = Icons.Filled.CreditCard,
                        title = stringResource(R.string.profile_cards_title),
                        subtitle = stringResource(R.string.profile_cards_subtitle),
                        onClick = onCardsClick
                    )
                    MenuDivider()
                    ProfileMenuRow(
                        icon = Icons.Filled.Notifications,
                        title = stringResource(R.string.profile_notifications_title),
                        subtitle = stringResource(R.string.profile_notifications_subtitle),
                        onClick = onNotificationsSettingsClick
                    )
                    MenuDivider()
                    ProfileMenuRow(
                        icon = Icons.Filled.VisibilityOff,
                        title = stringResource(R.string.profile_hidden_title),
                        subtitle = stringResource(R.string.profile_hidden_subtitle),
                        badgeCount = hiddenCount,
                        onClick = onHiddenClick
                    )
                    MenuDivider()
                    ProfileMenuRow(
                        icon = Icons.Filled.AutoAwesome,
                        title = stringResource(R.string.profile_rules_title),
                        subtitle = stringResource(R.string.profile_rules_subtitle),
                        onClick = onRulesClick
                    )
                    MenuDivider()
                    ProfileMenuRow(
                        icon = Icons.Filled.Info,
                        title = stringResource(R.string.profile_about_title),
                        subtitle = stringResource(R.string.profile_about_subtitle, appVersion),
                        onClick = onAboutClick
                    )
                }
            }
        }
    }
}

@Composable
private fun SectionTitle(text: String) {
    Text(
        text = text.uppercase(),
        modifier = Modifier.padding(start = 4.dp),
        style = MaterialTheme.typography.labelMedium,
        color = MaterialTheme.colorScheme.onSurfaceVariant
    )
}

@Composable
private fun MenuDivider() {
    HorizontalDivider(color = MaterialTheme.colorScheme.outlineVariant)
}
