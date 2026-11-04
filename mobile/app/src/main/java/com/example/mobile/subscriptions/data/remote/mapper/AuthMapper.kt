package com.example.mobile.subscriptions.data.remote.mapper

import com.example.mobile.subscriptions.data.remote.dto.TokensDto
import com.example.mobile.subscriptions.domain.session.Session
import java.time.Instant


fun TokensDto.toSession(now: Instant): Session = Session(
    userId = user.id,
    email = user.email,
    displayName = user.display_name,
    accessToken = access_token,
    accessExpiresAt = now.plusSeconds(expires_in),
    refreshToken = refresh_token,
    refreshExpiresAt = now.plusSeconds(refresh_expires_in)
)