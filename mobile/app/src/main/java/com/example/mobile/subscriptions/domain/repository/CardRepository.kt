package com.example.mobile.subscriptions.domain.repository

import com.example.mobile.subscriptions.domain.model.BankCard

interface CardRepository {
    suspend fun getCards(includeInactive: Boolean = true): List<BankCard>
}