package com.example.mobile.subscriptions.ui.activity

import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.input.ImeAction
import androidx.compose.ui.text.input.KeyboardType
import androidx.compose.ui.tooling.preview.Preview
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import com.example.mobile.subscriptions.R
import com.example.mobile.subscriptions.ui.components.Auth.AuthErrorText
import com.example.mobile.subscriptions.ui.components.Auth.AuthPrimaryButton
import com.example.mobile.subscriptions.ui.components.Auth.AuthScreenLayout
import com.example.mobile.subscriptions.ui.components.Auth.AuthSwitchRow
import com.example.mobile.subscriptions.ui.components.Auth.AuthTextField
import com.example.mobile.subscriptions.ui.theme.SubscriptionsTheme
import com.example.mobile.subscriptions.ui.util.asString
import com.example.mobile.subscriptions.ui.viewmodel.RegistrationUiState
import com.example.mobile.subscriptions.ui.viewmodel.RegistrationViewModel
import org.koin.androidx.compose.koinViewModel

@Composable
fun RegistrationScreen(
    modifier: Modifier = Modifier,
    onLoginClick: () -> Unit = {},
    viewModel: RegistrationViewModel = koinViewModel()
) {
    val state by viewModel.uiState.collectAsStateWithLifecycle()

    RegistrationContent(
        state = state,
        onEmailChanged = viewModel::onEmailChanged,
        onPasswordChanged = viewModel::onPasswordChanged,
        onPasswordConfirmChanged = viewModel::onPasswordConfirmChanged,
        onDisplayNameChanged = viewModel::onDisplayNameChanged,
        onRegisterClick = viewModel::onRegisterClick,
        onLoginClick = onLoginClick,
        modifier = modifier
    )
}

@Composable
private fun RegistrationContent(
    state: RegistrationUiState,
    onEmailChanged: (String) -> Unit,
    onPasswordChanged: (String) -> Unit,
    onPasswordConfirmChanged: (String) -> Unit,
    onDisplayNameChanged: (String) -> Unit,
    onRegisterClick: () -> Unit,
    onLoginClick: () -> Unit,
    modifier: Modifier = Modifier
) {
    AuthScreenLayout(
        title = stringResource(R.string.auth_register_title),
        modifier = modifier
    ) {
        AuthTextField(
            value = state.email,
            onValueChange = onEmailChanged,
            label = stringResource(R.string.auth_email_label),
            error = state.emailError?.asString(),
            enabled = !state.isLoading,
            keyboardType = KeyboardType.Email
        )

        AuthTextField(
            value = state.password,
            onValueChange = onPasswordChanged,
            label = stringResource(R.string.auth_password_label),
            error = state.passwordError?.asString(),
            enabled = !state.isLoading,
            isPassword = true
        )

        AuthTextField(
            value = state.passwordConfirm,
            onValueChange = onPasswordConfirmChanged,
            label = stringResource(R.string.auth_password_confirm_label),
            error = state.passwordConfirmError?.asString(),
            enabled = !state.isLoading,
            isPassword = true
        )

        AuthTextField(
            value = state.displayName,
            onValueChange = onDisplayNameChanged,
            label = stringResource(R.string.auth_name_label),
            error = state.displayNameError?.asString(),
            enabled = !state.isLoading,
            imeAction = ImeAction.Done,
            onImeAction = onRegisterClick
        )

        state.generalError?.let { AuthErrorText(message = it.asString()) }

        AuthPrimaryButton(
            text = stringResource(R.string.auth_register_button),
            onClick = onRegisterClick,
            isLoading = state.isLoading
        )

        AuthSwitchRow(
            question = stringResource(R.string.auth_have_account),
            actionText = stringResource(R.string.auth_link_login),
            onActionClick = onLoginClick,
            enabled = !state.isLoading
        )
    }
}

@Preview(showBackground = true, backgroundColor = 0xFF0B0B0C)
@Composable
private fun PreviewRegistration() {
    SubscriptionsTheme {
        RegistrationContent(
            state = RegistrationUiState(email = "user@example.com"),
            onEmailChanged = {},
            onPasswordChanged = {},
            onPasswordConfirmChanged = {},
            onDisplayNameChanged = {},
            onRegisterClick = {},
            onLoginClick = {}
        )
    }
}