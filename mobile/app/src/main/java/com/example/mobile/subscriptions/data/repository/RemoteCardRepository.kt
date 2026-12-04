package com.example.mobile.subscriptions.data.repository

import com.example.mobile.subscriptions.data.remote.api.CardApi
import com.example.mobile.subscriptions.data.remote.mapper.toDomain
import com.example.mobile.subscriptions.data.remote.requireData
import com.example.mobile.subscriptions.data.remote.safeCall
import com.example.mobile.subscriptions.domain.model.BankCard
import com.example.mobile.subscriptions.domain.model.NewCard
import com.example.mobile.subscriptions.domain.repository.CardRepository

class RemoteCardRepository(
    private val api: CardApi
) : CardRepository {

    override suspend fun getCards(includeInactive: Boolean): List<BankCard> =
        safeCall { api.getCards(includeInactive) }
            .requireData()
            .map { it.toDomain() }

    override suspend fun addCard(card: NewCard): BankCard {
        TODO("Not yet implemented")
    }

    override suspend fun deleteCard(id: String): Int {
        TODO("Not yet implemented")
    }
}