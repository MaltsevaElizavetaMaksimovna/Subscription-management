package com.example.mobile.subscriptions.ui.components.SubscriptionForm

import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.text.BasicTextField
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.SolidColor
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.input.ImeAction
import androidx.compose.ui.text.input.KeyboardType
import androidx.compose.ui.tooling.preview.Preview
import androidx.compose.ui.unit.dp
import com.example.mobile.subscriptions.R
import com.example.mobile.subscriptions.domain.model.DEFAULT_CURRENCY
import com.example.mobile.subscriptions.ui.theme.SubscriptionsTheme
import com.example.mobile.subscriptions.util.currencySymbol

@Composable
fun AmountField(
    value: String,
    onValueChange: (String) -> Unit,
    modifier: Modifier = Modifier,
    isError: Boolean = false,
    currency: String = DEFAULT_CURRENCY
) {
    val scheme = MaterialTheme.colorScheme
    val textStyle = MaterialTheme.typography.headlineSmall.copy(
        color = scheme.onSurface,
        fontWeight = FontWeight.Bold
    )

    FormFieldSurface(modifier = modifier, isError = isError) {
        BasicTextField(
            value = value,
            onValueChange = onValueChange,
            modifier = Modifier.weight(1f),
            singleLine = true,
            textStyle = textStyle,
            cursorBrush = SolidColor(scheme.primary),
            keyboardOptions = KeyboardOptions(
                keyboardType = KeyboardType.Decimal,
                imeAction = ImeAction.Done
            ),
            decorationBox = { innerTextField ->
                Box(contentAlignment = Alignment.CenterStart) {
                    if (value.isEmpty()) {
                        Text(
                            text = stringResource(R.string.form_amount_placeholder),
                            style = textStyle.copy(color = scheme.onSurfaceVariant)
                        )
                    }
                    innerTextField()
                }
            }
        )

        Text(
            text = currencySymbol(currency),
            style = textStyle.copy(color = scheme.primary)
        )
    }
}

@Preview(showBackground = true, backgroundColor = 0xFF0B0B0C)
@Composable
private fun PreviewAmountField() {
    SubscriptionsTheme {
        AmountField(value = "590", onValueChange = {}, modifier = Modifier.padding(16.dp))
    }
}
