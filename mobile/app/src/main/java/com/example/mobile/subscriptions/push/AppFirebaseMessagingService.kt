package com.example.mobile.subscriptions.push

import android.annotation.SuppressLint
import android.app.PendingIntent
import android.content.Intent
import android.util.Log
import androidx.core.app.NotificationCompat
import androidx.core.app.NotificationManagerCompat
import com.example.mobile.subscriptions.MainActivity
import com.example.mobile.subscriptions.R
import com.example.mobile.subscriptions.data.repository.LocalNotificationRepository
import com.google.firebase.messaging.FirebaseMessagingService
import com.google.firebase.messaging.RemoteMessage
import kotlinx.coroutines.runBlocking
import org.koin.android.ext.android.inject
import java.util.UUID

class AppFirebaseMessagingService : FirebaseMessagingService() {

    private val registrar: PushRegistrar by inject()
    private val inbox: LocalNotificationRepository by inject()

    override fun onNewToken(token: String) {
        registrar.onNewToken(token)
    }

    override fun onMessageReceived(message: RemoteMessage) {
        Log.d(
            TAG,
            "data=${message.data} notification=${message.notification?.title} / ${message.notification?.body}"
        )

        val push = message.toPushPayload()

        try {
            runBlocking { inbox.onPushReceived(push) }
        } catch (e: Exception) {
            Log.w(TAG, "Не удалось сохранить уведомление", e)
        }

        show(
            title = push.title ?: typeTitle(push.type),
            body = push.body ?: fallbackBody(push.type)
        )
    }

    private fun RemoteMessage.toPushPayload(): PushPayload {
        val values = data
        return PushPayload(
            messageId = messageId ?: UUID.randomUUID().toString(),
            type = values["type"].nullIfBlank(),
            subscriptionId = values["subscription_id"].nullIfBlank(),
            title = (notification?.title ?: values["title"]).nullIfBlank(),
            body = (notification?.body ?: values["body"] ?: values["message"]).nullIfBlank(),
            sentAtMillis = sentTime.takeIf { it > 0L } ?: System.currentTimeMillis()
        )
    }

    private fun String?.nullIfBlank(): String? = this?.takeIf { it.isNotBlank() }

    private fun typeTitle(type: String?): String = getString(
        when (type) {
            "price_increase" -> R.string.notif_settings_price_title
            "trial_ending" -> R.string.notif_settings_trial_title
            "missed_charge" -> R.string.notif_settings_missed_title
            "new_finding" -> R.string.notif_settings_finding_title
            "upcoming_charge" -> R.string.notif_settings_upcoming_title
            else -> R.string.push_default_title
        }
    )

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