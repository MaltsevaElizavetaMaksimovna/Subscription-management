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
import androidx.compose.ui.text.input.KeyboardCapitalization
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.tooling.preview.Preview
import androidx.compose.ui.unit.dp
import com.example.mobile.subscriptions.R
import com.example.mobile.subscriptions.ui.components.SubscriptionDetails.MerchantAvatar
import com.example.mobile.subscriptions.ui.theme.SubscriptionsTheme

@Composable
fun RecipientField(
    name: String,
    onNameChange: (String) -> Unit,
    readOnly: Boolean,
    modifier: Modifier = Modifier,
    iconUrl: String? = null,
    isError: Boolean = false
) {
    val scheme = MaterialTheme.colorScheme
    val textStyle = MaterialTheme.typography.titleMedium.copy(
        color = scheme.onSurface,
        fontWeight = FontWeight.SemiBold
    )

    FormFieldSurface(modifier = modifier, isError = isError) {
        MerchantAvatar(name = name, iconUrl = iconUrl, size = 40.dp)

        if (readOnly) {
            Text(
                text = name,
                modifier = Modifier.weight(1f),
                maxLines = 1,
                overflow = TextOverflow.Ellipsis,
                style = textStyle
            )
        } else {
            BasicTextField(
                value = name,
                onValueChange = onNameChange,
                modifier = Modifier.weight(1f),
                singleLine = true,
                textStyle = textStyle,
                cursorBrush = SolidColor(scheme.primary),
                keyboardOptions = KeyboardOptions(
                    capitalization = KeyboardCapitalization.Sentences,
                    imeAction = ImeAction.Next
                ),
                decorationBox = { innerTextField ->
                    Box(contentAlignment = Alignment.CenterStart) {
                        if (name.isEmpty()) {
                            Text(
                                text = stringResource(R.string.form_recipient_placeholder),
                                style = textStyle.copy(
                                    color = scheme.onSurfaceVariant,
                                    fontWeight = FontWeight.Normal
                                )
                            )
                        }
                        innerTextField()
                    }
                }
            )
        }
    }
}

@Preview(showBackground = true, backgroundColor = 0xFF0B0B0C)
@Composable
private fun PreviewRecipientField() {
    SubscriptionsTheme {
        RecipientField(
            name = "Видеолекции",
            onNameChange = {},
            readOnly = false,
            modifier = Modifier.padding(16.dp)
        )
    }
}

@Preview(showBackground = true, backgroundColor = 0xFF0B0B0C)
@Composable
private fun PreviewRecipientFieldReadOnly() {
    SubscriptionsTheme {
        RecipientField(
            name = "КиноМир",
            onNameChange = {},
            readOnly = true,
            modifier = Modifier.padding(16.dp)
        )
    }
}
