package com.example.mobile.subscriptions.data.remote.mapper

import com.example.mobile.subscriptions.data.remote.dto.NotificationSettingsDto
import com.example.mobile.subscriptions.domain.model.NotificationSettings

fun NotificationSettingsDto.toDomain(): NotificationSettings = NotificationSettings(
    priceIncrease = price_increase,
    trialEnding = trial_ending,
    missedCharge = missed_charge,
    upcomingCharge = upcoming_charge,
    newFinding = new_finding
)

fun NotificationSettings.toDto(): NotificationSettingsDto = NotificationSettingsDto(
    price_increase = priceIncrease,
    trial_ending = trialEnding,
    missed_charge = missedCharge,
    new_finding = newFinding,
    upcoming_charge = upcomingCharge
)