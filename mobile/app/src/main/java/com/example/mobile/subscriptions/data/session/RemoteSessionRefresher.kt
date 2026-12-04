package com.example.mobile.subscriptions.data.session

import com.example.mobile.subscriptions.data.remote.api.AuthApi
import com.example.mobile.subscriptions.data.remote.dto.RefreshRequest
import com.example.mobile.subscriptions.data.remote.mapper.toSession
import com.example.mobile.subscriptions.data.remote.requireData
import com.example.mobile.subscriptions.data.remote.safeCall
import com.example.mobile.subscriptions.domain.session.Session
import com.example.mobile.subscriptions.domain.session.SessionRefresher
import java.time.Instant

class RemoteSessionRefresher(
    private val authApi: AuthApi,
    private val now: () -> Instant = Instant::now
) : SessionRefresher {

    override suspend fun refresh(refreshToken: String): Session =
        safeCall { authApi.refresh(RefreshRequest(refreshToken)) }
            .requireData()
            .toSession(now())
}