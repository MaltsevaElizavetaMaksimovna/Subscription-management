package com.example.mobile.subscriptions.domain.model

enum class NotificationSetting {
    PRICE_INCREASE,
    TRIAL_ENDING,
    MISSED_CHARGE,
    UPCOMING_CHARGE,
    NEW_FINDING
}

data class NotificationSettings(
    val priceIncrease: Boolean = true,
    val trialEnding: Boolean = true,
    val missedCharge: Boolean = true,
    val upcomingCharge: Boolean = true,
    val newFinding: Boolean = true
) {
    fun isEnabled(setting: NotificationSetting): Boolean = when (setting) {
        NotificationSetting.PRICE_INCREASE -> priceIncrease
        NotificationSetting.TRIAL_ENDING -> trialEnding
        NotificationSetting.MISSED_CHARGE -> missedCharge
        NotificationSetting.UPCOMING_CHARGE -> upcomingCharge
        NotificationSetting.NEW_FINDING -> newFinding
    }

    fun withEnabled(setting: NotificationSetting, enabled: Boolean): NotificationSettings =
        when (setting) {
            NotificationSetting.PRICE_INCREASE -> copy(priceIncrease = enabled)
            NotificationSetting.TRIAL_ENDING -> copy(trialEnding = enabled)
            NotificationSetting.MISSED_CHARGE -> copy(missedCharge = enabled)
            NotificationSetting.UPCOMING_CHARGE -> copy(upcomingCharge = enabled)
            NotificationSetting.NEW_FINDING -> copy(newFinding = enabled)
        }
}