package com.example.mobile.subscriptions.push

import android.app.NotificationChannel
import android.app.NotificationManager
import android.content.Context
import com.example.mobile.subscriptions.R

object NotificationChannels {
    const val EVENTS = "subscription_events"

    fun create(context: Context) {
        val channel = NotificationChannel(
            EVENTS,
            context.getString(R.string.push_channel_name),
            NotificationManager.IMPORTANCE_DEFAULT
        )
        context.getSystemService(NotificationManager::class.java)
            .createNotificationChannel(channel)
    }
}