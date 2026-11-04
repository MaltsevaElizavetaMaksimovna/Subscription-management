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
import com.example.mobile.subscriptions.ui.viewmodel.LoginUiState
import com.example.mobile.subscriptions.ui.viewmodel.LoginViewModel
import org.koin.androidx.compose.koinViewModel


@Composable
fun LoginScreen(
    modifier: Modifier = Modifier,
    onRegisterClick: () -> Unit = {},
    viewModel: LoginViewModel = koinViewModel()
) {
    val state by viewModel.uiState.collectAsStateWithLifecycle()

    LoginContent(
        state = state,
        onEmailChanged = viewModel::onEmailChanged,
        onPasswordChanged = viewModel::onPasswordChanged,
        onLoginClick = viewModel::onLoginClick,
        onRegisterClick = onRegisterClick,
        modifier = modifier
    )
}

@Composable
private fun LoginContent(
    state: LoginUiState,
    onEmailChanged: (String) -> Unit,
    onPasswordChanged: (String) -> Unit,
    onLoginClick: () -> Unit,
    onRegisterClick: () -> Unit,
    modifier: Modifier = Modifier
) {
    AuthScreenLayout(
        title = stringResource(R.string.auth_login_title),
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
            isPassword = true,
            imeAction = ImeAction.Done,
            onImeAction = onLoginClick
        )

        state.generalError?.let { AuthErrorText(message = it.asString()) }

        AuthPrimaryButton(
            text = stringResource(R.string.auth_login_button),
            onClick = onLoginClick,
            isLoading = state.isLoading
        )

        AuthSwitchRow(
            question = stringResource(R.string.auth_no_account),
            actionText = stringResource(R.string.auth_link_register),
            onActionClick = onRegisterClick,
            enabled = !state.isLoading
        )
    }
}

@Preview(showBackground = true, backgroundColor = 0xFF0B0B0C)
@Composable
private fun PreviewLogin() {
    SubscriptionsTheme {
        LoginContent(
            state = LoginUiState(email = "demo@example.com"),
            onEmailChanged = {},
            onPasswordChanged = {},
            onLoginClick = {},
            onRegisterClick = {}
        )
    }
}