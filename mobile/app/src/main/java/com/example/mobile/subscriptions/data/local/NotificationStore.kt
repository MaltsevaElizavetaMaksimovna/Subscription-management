package com.example.mobile.subscriptions.data.local

import android.content.Context
import kotlinx.serialization.Serializable
import kotlinx.serialization.builtins.ListSerializer
import kotlinx.serialization.json.Json

@Serializable
data class StoredNotification(
    val id: String,
    val userId: String,
    val type: String,
    val subscriptionId: String? = null,
    val title: String? = null,
    val body: String? = null,
    val createdAtMillis: Long,
    val isRead: Boolean = false
)

class NotificationStore(context: Context) {

    private val prefs =
        context.applicationContext.getSharedPreferences(FILE_NAME, Context.MODE_PRIVATE)
    private val json = Json { ignoreUnknownKeys = true }
    private val serializer = ListSerializer(StoredNotification.serializer())
    private val lock = Any()

    fun load(): List<StoredNotification> = synchronized(lock) { read() }

    fun update(
        transform: (List<StoredNotification>) -> List<StoredNotification>
    ): List<StoredNotification> = synchronized(lock) {
        val updated = transform(read())
        prefs.edit().putString(KEY, json.encodeToString(serializer, updated)).apply()
        updated
    }

    private fun read(): List<StoredNotification> {
        val raw = prefs.getString(KEY, null) ?: return emptyList()
        return try {
            json.decodeFromString(serializer, raw)
        } catch (e: Exception) {
            emptyList()
        }
    }

    private companion object {
        const val FILE_NAME = "notifications"
        const val KEY = "items"
    }
}