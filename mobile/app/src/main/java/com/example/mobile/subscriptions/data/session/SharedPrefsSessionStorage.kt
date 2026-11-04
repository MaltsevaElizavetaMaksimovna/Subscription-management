package com.example.mobile.subscriptions.data.session

import android.content.Context
import android.content.SharedPreferences
import com.example.mobile.subscriptions.domain.session.Session
import com.example.mobile.subscriptions.domain.session.SessionStorage
import java.time.Instant

class SharedPrefsSessionStorage(context: Context) : SessionStorage {

    private val prefs: SharedPreferences =
        context.applicationContext.getSharedPreferences(FILE_NAME, Context.MODE_PRIVATE)

    override fun load(): Session? {
        val userId = prefs.getString(KEY_USER_ID, null) ?: return null
        val accessToken = prefs.getString(KEY_ACCESS_TOKEN, null) ?: return null
        val refreshToken = prefs.getString(KEY_REFRESH_TOKEN, null) ?: return null
        return Session(
            userId = userId,
            email = prefs.getString(KEY_EMAIL, null).orEmpty(),
            displayName = prefs.getString(KEY_DISPLAY_NAME, null),
            accessToken = accessToken,
            accessExpiresAt = Instant.ofEpochSecond(prefs.getLong(KEY_ACCESS_EXPIRES_AT, 0L)),
            refreshToken = refreshToken,
            refreshExpiresAt = Instant.ofEpochSecond(prefs.getLong(KEY_REFRESH_EXPIRES_AT, 0L))
        )
    }

    override fun save(session: Session) {
        prefs.edit()
            .putString(KEY_USER_ID, session.userId)
            .putString(KEY_EMAIL, session.email)
            .putString(KEY_DISPLAY_NAME, session.displayName)
            .putString(KEY_ACCESS_TOKEN, session.accessToken)
            .putLong(KEY_ACCESS_EXPIRES_AT, session.accessExpiresAt.epochSecond)
            .putString(KEY_REFRESH_TOKEN, session.refreshToken)
            .putLong(KEY_REFRESH_EXPIRES_AT, session.refreshExpiresAt.epochSecond)
            .commit()
    }

    override fun clear() {
        prefs.edit().clear().commit()
    }

    private companion object {
        const val FILE_NAME = "session"
        const val KEY_USER_ID = "user_id"
        const val KEY_EMAIL = "email"
        const val KEY_DISPLAY_NAME = "display_name"
        const val KEY_ACCESS_TOKEN = "access_token"
        const val KEY_ACCESS_EXPIRES_AT = "access_expires_at"
        const val KEY_REFRESH_TOKEN = "refresh_token"
        const val KEY_REFRESH_EXPIRES_AT = "refresh_expires_at"
    }
}