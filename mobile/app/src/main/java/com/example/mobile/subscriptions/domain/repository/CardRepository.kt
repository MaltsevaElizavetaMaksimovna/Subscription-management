package com.example.mobile.subscriptions.domain.repository

import com.example.mobile.subscriptions.domain.model.BankCard
import com.example.mobile.subscriptions.domain.model.NewCard

interface CardRepository {
    suspend fun getCards(includeInactive: Boolean = true): List<BankCard>

    suspend fun addCard(card: NewCard): BankCard

    suspend fun deleteCard(id: String): Int
}