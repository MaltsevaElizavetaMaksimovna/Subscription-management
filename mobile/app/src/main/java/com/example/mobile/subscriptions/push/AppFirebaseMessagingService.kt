package com.example.mobile.subscriptions.push

import android.annotation.SuppressLint
import android.app.PendingIntent
import android.content.Intent
import android.util.Log
import androidx.core.app.NotificationCompat
import androidx.core.app.NotificationManagerCompat
import com.example.mobile.subscriptions.MainActivity
import com.example.mobile.subscriptions.R
import com.google.firebase.messaging.FirebaseMessagingService
import com.google.firebase.messaging.RemoteMessage
import org.koin.android.ext.android.inject

class AppFirebaseMessagingService : FirebaseMessagingService() {

    private val registrar: PushRegistrar by inject()

    override fun onNewToken(token: String) {
        registrar.onNewToken(token)
    }

    override fun onMessageReceived(message: RemoteMessage) {
        val data = message.data
        Log.d(
            TAG,
            "data=$data notification=${message.notification?.title} / ${message.notification?.body}"
        )

        val type = data["type"]
        val title = message.notification?.title
            ?: data["title"]
            ?: getString(R.string.push_default_title)
        val body = message.notification?.body
            ?: data["body"]
            ?: data["message"]
            ?: fallbackBody(type)
        show(title, body)
    }

    private fun fallbackBody(type: String?): String = getString(
        when (type) {
            "price_increase" -> R.string.push_fallback_price_increase
            "trial_ending" -> R.string.push_fallback_trial_ending
            "missed_charge" -> R.string.push_fallback_missed_charge
            "new_finding" -> R.string.push_fallback_new_finding
            "upcoming_charge" -> R.string.push_fallback_upcoming_charge
            else -> R.string.push_fallback_unknown
        }
    )

    @SuppressLint("MissingPermission")
    private fun show(title: String, body: String) {
        val manager = NotificationManagerCompat.from(this)
        if (!manager.areNotificationsEnabled()) return

        val openApp = PendingIntent.getActivity(
            this,
            0,
            Intent(this, MainActivity::class.java)
                .addFlags(Intent.FLAG_ACTIVITY_SINGLE_TOP or Intent.FLAG_ACTIVITY_CLEAR_TOP),
            PendingIntent.FLAG_IMMUTABLE or PendingIntent.FLAG_UPDATE_CURRENT
        )

        val notification = NotificationCompat.Builder(this, NotificationChannels.EVENTS)
            .setSmallIcon(R.drawable.ic_stat_notification)
            .setContentTitle(title)
            .setContentText(body)
            .setStyle(NotificationCompat.BigTextStyle().bigText(body))
            .setAutoCancel(true)
            .setContentIntent(openApp)
            .build()

        manager.notify(System.currentTimeMillis().toInt(), notification)
    }

    private companion object {
        const val TAG = "Push"
    }
}