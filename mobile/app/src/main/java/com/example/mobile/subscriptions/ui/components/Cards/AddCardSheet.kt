package com.example.mobile.subscriptions.ui.components.Cards

import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.imePadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.Close
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.Icon
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.ModalBottomSheet
import androidx.compose.material3.Text
import androidx.compose.material3.rememberModalBottomSheetState
import androidx.compose.runtime.Composable
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.input.ImeAction
import androidx.compose.ui.text.input.KeyboardType
import androidx.compose.ui.unit.dp
import com.example.mobile.subscriptions.R
import com.example.mobile.subscriptions.domain.model.CardType
import com.example.mobile.subscriptions.domain.model.PaymentSystem
import com.example.mobile.subscriptions.ui.components.Auth.AuthErrorText
import com.example.mobile.subscriptions.ui.components.Auth.AuthPrimaryButton
import com.example.mobile.subscriptions.ui.components.Auth.AuthTextField
import com.example.mobile.subscriptions.ui.components.SectionTitle
import com.example.mobile.subscriptions.ui.components.SegmentedControl
import com.example.mobile.subscriptions.ui.util.asString
import com.example.mobile.subscriptions.ui.viewmodel.CardFormState
import kotlinx.coroutines.launch

@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun AddCardSheet(
    form: CardFormState,
    onLast4Changed: (String) -> Unit,
    onCardTypeChanged: (CardType) -> Unit,
    onPaymentSystemChanged: (PaymentSystem) -> Unit,
    onBankNameChanged: (String) -> Unit,
    onCardNameChanged: (String) -> Unit,
    onSaveClick: () -> Unit,
    onDismiss: () -> Unit
) {
    val scheme = MaterialTheme.colorScheme
    val sheetState = rememberModalBottomSheetState(skipPartiallyExpanded = true)
    val scope = rememberCoroutineScope()

    fun closeSheet() {
        scope.launch {
            sheetState.hide()
            onDismiss()
        }
    }

    val selectType: (Int) -> Unit = { onCardTypeChanged(CardType.entries[it]) }
    val selectSystem: (Int) -> Unit = { onPaymentSystemChanged(PaymentSystem.entries[it]) }

    ModalBottomSheet(
        onDismissRequest = onDismiss,
        sheetState = sheetState,
        containerColor = scheme.surface,
        contentColor = scheme.onSurface
    ) {
        Column(
            modifier = Modifier
                .fillMaxWidth()
                .imePadding()
                .verticalScroll(rememberScrollState())
                .padding(start = 16.dp, end = 16.dp, bottom = 16.dp),
            verticalArrangement = Arrangement.spacedBy(16.dp)
        ) {
            Row(
                modifier = Modifier.fillMaxWidth(),
                verticalAlignment = Alignment.CenterVertically
            ) {
                Text(
                    text = stringResource(R.string.cards_form_title),
                    modifier = Modifier.weight(1f),
                    style = MaterialTheme.typography.titleLarge,
                    fontWeight = FontWeight.Bold
                )

                Box(
                    modifier = Modifier
                        .size(36.dp)
                        .clip(CircleShape)
                        .background(scheme.secondary)
                        .clickable(role = Role.Button) { closeSheet() },
                    contentAlignment = Alignment.Center
                ) {
                    Icon(
                        imageVector = Icons.Filled.Close,
                        contentDescription = stringResource(R.string.cd_close),
                        tint = scheme.onSurface,
                        modifier = Modifier.size(20.dp)
                    )
                }
            }

            AuthTextField(
                value = form.last4,
                onValueChange = onLast4Changed,
                label = stringResource(R.string.cards_form_last4),
                error = form.last4Error?.asString(),
                enabled = !form.isSaving,
                keyboardType = KeyboardType.Number
            )

            Column(verticalArrangement = Arrangement.spacedBy(8.dp)) {
                SectionTitle(text = stringResource(R.string.cards_form_type))
                SegmentedControl(
                    options = CardType.entries.map { stringResource(it.labelRes()) },
                    selectedIndex = CardType.entries.indexOf(form.cardType),
                    onSelect = selectType.takeUnless { form.isSaving }
                )
            }

            Column(verticalArrangement = Arrangement.spacedBy(8.dp)) {
                SectionTitle(text = stringResource(R.string.cards_form_system))
                SegmentedControl(
                    options = PaymentSystem.entries.map { stringResource(it.labelRes()) },
                    selectedIndex = PaymentSystem.entries.indexOf(form.paymentSystem),
                    onSelect = selectSystem.takeUnless { form.isSaving }
                )
            }

            AuthTextField(
                value = form.bankName,
                onValueChange = onBankNameChanged,
                label = stringResource(R.string.cards_form_bank),
                error = form.bankNameError?.asString(),
                enabled = !form.isSaving
            )

            AuthTextField(
                value = form.cardName,
                onValueChange = onCardNameChanged,
                label = stringResource(R.string.cards_form_name),
                error = form.cardNameError?.asString(),
                enabled = !form.isSaving,
                imeAction = ImeAction.Done,
                onImeAction = onSaveClick
            )

            form.generalError?.let { AuthErrorText(message = it.asString()) }

            AuthPrimaryButton(
                text = stringResource(R.string.cards_form_submit),
                onClick = onSaveClick,
                isLoading = form.isSaving
            )
        }
    }
}