package com.example.mobile.subscriptions.data.mock

import com.example.mobile.subscriptions.domain.model.BankCard
import com.example.mobile.subscriptions.domain.repository.CardRepository

object MockCards {
    private val cards = listOf(
        BankCard(id = "card-9082", last4 = "9082"),
        BankCard(id = "card-4417", last4 = "4417")
    )

    fun all(): List<BankCard> = cards

    fun idFor(last4: String): String? = cards.firstOrNull { it.last4 == last4 }?.id
}

class MockCardRepository(
    private val simulateLatency: suspend () -> Unit = {}
) : CardRepository {
    override suspend fun getCards(includeInactive: Boolean): List<BankCard> {
        simulateLatency()
        return MockCards.all().filter { includeInactive || it.isActive }
    }
}