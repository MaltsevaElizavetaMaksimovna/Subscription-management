package com.example.mobile.subscriptions.ui.components.SubscriptionForm

import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.filled.KeyboardArrowRight
import androidx.compose.material.icons.filled.CalendarToday
import androidx.compose.material3.DatePicker
import androidx.compose.material3.DatePickerDialog
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.Icon
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.SelectableDates
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.material3.rememberDatePickerState
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.platform.LocalFocusManager
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.tooling.preview.Preview
import androidx.compose.ui.unit.dp
import com.example.mobile.subscriptions.R
import com.example.mobile.subscriptions.ui.theme.SubscriptionsTheme
import com.example.mobile.subscriptions.ui.util.daysAgoText
import com.example.mobile.subscriptions.ui.util.fullDateText
import com.example.mobile.subscriptions.ui.util.relativeDaysText
import java.time.Instant
import java.time.LocalDate
import java.time.ZoneOffset
import java.time.temporal.ChronoUnit

@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun DateField(
    date: LocalDate?,
    today: LocalDate,
    minDate: LocalDate,
    onDateSelected: (LocalDate) -> Unit,
    modifier: Modifier = Modifier,
    isError: Boolean = false
) {
    val scheme = MaterialTheme.colorScheme
    val focusManager = LocalFocusManager.current
    var showPicker by rememberSaveable { mutableStateOf(false) }

    FormFieldSurface(
        modifier = modifier,
        isError = isError,
        onClick = {
            focusManager.clearFocus()
            showPicker = true
        }
    ) {
        Box(
            modifier = Modifier
                .size(40.dp)
                .clip(RoundedCornerShape(12.dp))
                .background(scheme.secondary),
            contentAlignment = Alignment.Center
        ) {
            Icon(
                imageVector = Icons.Filled.CalendarToday,
                contentDescription = null,
                tint = scheme.primary,
                modifier = Modifier.size(20.dp)
            )
        }

        Column(modifier = Modifier.weight(1f)) {
            if (date == null) {
                Text(
                    text = stringResource(R.string.form_date_placeholder),
                    style = MaterialTheme.typography.titleMedium,
                    color = scheme.onSurfaceVariant
                )
            } else {
                Text(
                    text = "${fullDateText(date)} ${date.year}",
                    style = MaterialTheme.typography.titleMedium,
                    fontWeight = FontWeight.SemiBold,
                    color = scheme.onSurface
                )
                Text(
                    text = dateHint(date, today),
                    style = MaterialTheme.typography.bodySmall,
                    color = scheme.onSurfaceVariant
                )
            }
        }

        Icon(
            imageVector = Icons.AutoMirrored.Filled.KeyboardArrowRight,
            contentDescription = null,
            tint = scheme.onSurfaceVariant,
            modifier = Modifier.size(24.dp)
        )
    }

    if (showPicker) {
        val selectableDates = remember(minDate) {
            object : SelectableDates {
                override fun isSelectableDate(utcTimeMillis: Long): Boolean =
                    utcTimeMillis >= minDate.toUtcMillis()
            }
        }
        val pickerState = rememberDatePickerState(
            initialSelectedDateMillis = (date ?: minDate).toUtcMillis(),
            selectableDates = selectableDates
        )

        DatePickerDialog(
            onDismissRequest = { showPicker = false },
            confirmButton = {
                TextButton(
                    enabled = pickerState.selectedDateMillis != null,
                    onClick = {
                        pickerState.selectedDateMillis?.let { onDateSelected(it.toUtcLocalDate()) }
                        showPicker = false
                    }
                ) {
                    Text(stringResource(R.string.form_date_confirm))
                }
            },
            dismissButton = {
                TextButton(onClick = { showPicker = false }) {
                    Text(stringResource(R.string.dialog_cancel))
                }
            }
        ) {
            DatePicker(state = pickerState)
        }
    }
}

@Composable
private fun dateHint(date: LocalDate, today: LocalDate): String {
    val days = ChronoUnit.DAYS.between(today, date)
    return if (days >= 0) {
        relativeDaysText(days)
    } else {
        stringResource(R.string.next_charge_expected_ago, daysAgoText(-days))
    }
}

private fun LocalDate.toUtcMillis(): Long =
    atStartOfDay(ZoneOffset.UTC).toInstant().toEpochMilli()

private fun Long.toUtcLocalDate(): LocalDate =
    Instant.ofEpochMilli(this).atZone(ZoneOffset.UTC).toLocalDate()

@Preview(showBackground = true, backgroundColor = 0xFF0B0B0C)
@Composable
private fun PreviewDateField() {
    SubscriptionsTheme {
        DateField(
            date = LocalDate.of(2026, 11, 15),
            today = LocalDate.of(2026, 11, 12),
            minDate = LocalDate.of(2026, 11, 12),
            onDateSelected = {},
            modifier = Modifier.padding(16.dp)
        )
    }
}
