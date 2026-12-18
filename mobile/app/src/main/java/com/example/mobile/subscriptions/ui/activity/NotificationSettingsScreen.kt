package com.example.mobile.subscriptions.ui.activity

import androidx.annotation.StringRes
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.selection.toggleable
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.filled.TrendingUp
import androidx.compose.material.icons.filled.Error
import androidx.compose.material.icons.filled.HourglassTop
import androidx.compose.material.icons.filled.Schedule
import androidx.compose.material.icons.filled.Search
import androidx.compose.material3.Button
import androidx.compose.material3.Card
import androidx.compose.material3.CardDefaults
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.HorizontalDivider
import androidx.compose.material3.Icon
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Scaffold
import androidx.compose.material3.SnackbarHost
import androidx.compose.material3.SnackbarHostState
import androidx.compose.material3.Switch
import androidx.compose.material3.SwitchDefaults
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.remember
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import com.example.mobile.subscriptions.R
import com.example.mobile.subscriptions.domain.model.NotificationSetting
import com.example.mobile.subscriptions.ui.components.ScreenTopBar
import com.example.mobile.subscriptions.ui.viewmodel.NotificationSettingsUiState
import com.example.mobile.subscriptions.ui.viewmodel.NotificationSettingsViewModel
import org.koin.androidx.compose.koinViewModel

@Composable
fun NotificationSettingsScreen(
    modifier: Modifier = Modifier,
    onBackClick: () -> Unit = {},
    viewModel: NotificationSettingsViewModel = koinViewModel()
) {
    val uiState by viewModel.uiState.collectAsStateWithLifecycle()
    val snackbarHostState = remember { SnackbarHostState() }

    LaunchedEffect(viewModel) {
        viewModel.events.collect { message -> snackbarHostState.showSnackbar(message) }
    }

    Scaffold(
        modifier = modifier,
        topBar = {
            ScreenTopBar(
                title = stringResource(R.string.notif_settings_title),
                onBackClick = onBackClick
            )
        },
        snackbarHost = { SnackbarHost(snackbarHostState) }
    ) { innerPadding ->
        Box(
            modifier = Modifier
                .fillMaxSize()
                .padding(innerPadding)
        ) {
            when (val state = uiState) {
                NotificationSettingsUiState.Loading -> CenteredContent {
                    CircularProgressIndicator()
                }

                NotificationSettingsUiState.Error -> CenteredContent {
                    Text(
                        text = stringResource(R.string.notif_settings_error),
                        style = MaterialTheme.typography.bodyLarge,
                        color = MaterialTheme.colorScheme.onSurface
                    )
                    Spacer(modifier = Modifier.height(12.dp))
                    Button(onClick = viewModel::load) {
                        Text(stringResource(R.string.action_retry))
                    }
                }

                is NotificationSettingsUiState.Success -> SettingsContent(
                    state = state,
                    onToggle = viewModel::onToggle
                )
            }
        }
    }
}

@Composable
private fun SettingsContent(
    state: NotificationSettingsUiState.Success,
    onToggle: (NotificationSetting, Boolean) -> Unit
) {
    val scheme = MaterialTheme.colorScheme

    Column(
        modifier = Modifier
            .fillMaxSize()
            .verticalScroll(rememberScrollState())
            .padding(horizontal = 16.dp, vertical = 8.dp),
        verticalArrangement = Arrangement.spacedBy(12.dp)
    ) {
        Text(
            text = stringResource(R.string.notif_settings_hint),
            modifier = Modifier.padding(horizontal = 4.dp),
            style = MaterialTheme.typography.bodyMedium,
            color = scheme.onSurfaceVariant
        )

        Card(
            modifier = Modifier.fillMaxWidth(),
            shape = RoundedCornerShape(16.dp),
            colors = CardDefaults.cardColors(containerColor = scheme.surface)
        ) {
            val settings = NotificationSetting.entries
            settings.forEachIndexed { index, setting ->
                SettingRow(
                    setting = setting,
                    checked = state.settings.isEnabled(setting),
                    onCheckedChange = { onToggle(setting, it) }
                )
                if (index < settings.lastIndex) {
                    HorizontalDivider(color = scheme.outlineVariant)
                }
            }
        }
    }
}

@Composable
private fun SettingRow(
    setting: NotificationSetting,
    checked: Boolean,
    onCheckedChange: (Boolean) -> Unit
) {
    val scheme = MaterialTheme.colorScheme
    val meta = setting.meta()

    Row(
        modifier = Modifier
            .fillMaxWidth()
            .toggleable(value = checked, role = Role.Switch, onValueChange = onCheckedChange)
            .padding(horizontal = 14.dp, vertical = 12.dp),
        verticalAlignment = Alignment.CenterVertically,
        horizontalArrangement = Arrangement.spacedBy(12.dp)
    ) {
        Box(
            modifier = Modifier
                .size(40.dp)
                .clip(RoundedCornerShape(12.dp))
                .background(scheme.secondary),
            contentAlignment = Alignment.Center
        ) {
            Icon(
                imageVector = meta.icon,
                contentDescription = null,
                tint = scheme.primary,
                modifier = Modifier.size(20.dp)
            )
        }

        Column(modifier = Modifier.weight(1f)) {
            Text(
                text = stringResource(meta.title),
                style = MaterialTheme.typography.bodyLarge,
                fontWeight = FontWeight.Medium,
                color = scheme.onSurface
            )
            Text(
                text = stringResource(meta.subtitle),
                style = MaterialTheme.typography.bodySmall,
                color = scheme.onSurfaceVariant
            )
        }

        Switch(
            checked = checked,
            onCheckedChange = null,
            colors = SwitchDefaults.colors(
                checkedThumbColor = scheme.onPrimary,
                checkedTrackColor = scheme.primary,
                uncheckedThumbColor = scheme.onSurfaceVariant,
                uncheckedTrackColor = scheme.secondary,
                uncheckedBorderColor = scheme.outlineVariant
            )
        )
    }
}

private data class SettingMeta(
    val icon: ImageVector,
    @StringRes val title: Int,
    @StringRes val subtitle: Int
)

private fun NotificationSetting.meta(): SettingMeta = when (this) {
    NotificationSetting.PRICE_INCREASE -> SettingMeta(
        Icons.AutoMirrored.Filled.TrendingUp,
        R.string.notif_settings_price_title,
        R.string.notif_settings_price_subtitle
    )

    NotificationSetting.TRIAL_ENDING -> SettingMeta(
        Icons.Filled.HourglassTop,
        R.string.notif_settings_trial_title,
        R.string.notif_settings_trial_subtitle
    )

    NotificationSetting.MISSED_CHARGE -> SettingMeta(
        Icons.Filled.Error,
        R.string.notif_settings_missed_title,
        R.string.notif_settings_missed_subtitle
    )

    NotificationSetting.UPCOMING_CHARGE -> SettingMeta(
        Icons.Filled.Schedule,
        R.string.notif_settings_upcoming_title,
        R.string.notif_settings_upcoming_subtitle
    )

    NotificationSetting.NEW_FINDING -> SettingMeta(
        Icons.Filled.Search,
        R.string.notif_settings_finding_title,
        R.string.notif_settings_finding_subtitle
    )
}

@Composable
private fun CenteredContent(content: @Composable () -> Unit) {
    Column(
        modifier = Modifier
            .fillMaxSize()
            .padding(horizontal = 24.dp),
        horizontalAlignment = Alignment.CenterHorizontally,
        verticalArrangement = Arrangement.Center
    ) {
        content()
    }
}