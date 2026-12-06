package com.example.mobile.subscriptions.data.mock

import com.example.mobile.subscriptions.data.remote.dto.ApiErrorCode
import com.example.mobile.subscriptions.domain.error.ApiException
import com.example.mobile.subscriptions.domain.model.BankCard
import com.example.mobile.subscriptions.domain.model.CARD_TEXT_MAX_LENGTH
import com.example.mobile.subscriptions.domain.model.CardType
import com.example.mobile.subscriptions.domain.model.LinkedCard
import com.example.mobile.subscriptions.domain.model.NewCard
import com.example.mobile.subscriptions.domain.model.PaymentSystem
import com.example.mobile.subscriptions.domain.repository.CardRepository
import java.util.UUID

object MockCards {
    private val cards = mutableListOf(
        BankCard(
            id = "card-9082",
            last4 = "9082",
            cardType = CardType.DEBIT,
            paymentSystem = PaymentSystem.MIR
        ),
        BankCard(
            id = "card-4417",
            last4 = "4417",
            cardType = CardType.CREDIT,
            paymentSystem = PaymentSystem.VISA,
            name = "Для подписок"
        )
    )

    fun all(): List<BankCard> = cards.toList()

    fun idFor(last4: String): String? = cards.firstOrNull { it.last4 == last4 }?.id

    fun add(card: BankCard) {
        cards += card
    }

    fun remove(id: String) {
        cards.removeAll { it.id == id }
    }

    private val availableCards = mutableListOf(
        BankCard(
            id = "card-avail-5916",
            last4 = "5916",
            cardType = CardType.DEBIT,
            paymentSystem = PaymentSystem.VISA,
            bankName = "Т-Банк",
            name = "Накопительная"
        ),
        BankCard(
            id = "card-avail-1560",
            last4 = "1560",
            cardType = CardType.CREDIT,
            paymentSystem = PaymentSystem.MIR,
            bankName = "Альфа-Банк",
            name = "Кредитка"
        )
    )

    fun available(): List<BankCard> = availableCards.toList()

    fun takeAvailable(id: String): BankCard? {
        val card = availableCards.firstOrNull { it.id == id } ?: return null
        availableCards.remove(card)
        return card
    }
}

class MockCardRepository(
    private val subscriptions: MockSubscriptionRepository,
    private val failWith: (operation: String) -> ApiException? = { null },
    private val simulateLatency: suspend () -> Unit = {}
) : CardRepository {

    override suspend fun getCards(includeInactive: Boolean): List<BankCard> {
        simulateLatency()
        fail(OP_LIST)
        return MockCards.all().filter { includeInactive || it.isActive }
    }

    override suspend fun addCard(card: NewCard): BankCard {
        simulateLatency()
        fail(OP_ADD)

        val bankName = card.bankName.trim()
        val name = card.name?.trim()?.takeIf { it.isNotEmpty() }

        val errors = linkedMapOf<String, String>()
        when {
            !LAST4_REGEX.matches(card.last4) -> errors["card_number"] = "должно быть ровно 4 цифры"
            MockCards.all().count { it.isActive } >= MAX_CARDS ->
                errors["card_number"] = "не больше $MAX_CARDS карт"
        }
        if (bankName.isEmpty() || bankName.length > CARD_TEXT_MAX_LENGTH) {
            errors["bank_name"] = "от 1 до $CARD_TEXT_MAX_LENGTH символов"
        }
        if (name != null && name.length > CARD_TEXT_MAX_LENGTH) {
            errors["card_name"] = "не больше $CARD_TEXT_MAX_LENGTH символов"
        }
        if (errors.isNotEmpty()) {
            throw ApiException(ApiErrorCode.VALIDATION_ERROR, "Ошибка валидации данных", errors)
        }

        val created = BankCard(
            id = "card-${UUID.randomUUID()}",
            last4 = card.last4,
            cardType = card.cardType,
            paymentSystem = card.paymentSystem,
            bankName = bankName,
            name = name
        )
        MockCards.add(created)
        return created
    }

    override suspend fun deleteCard(id: String): Int {
        simulateLatency()
        fail(OP_DELETE)

        if (MockCards.all().none { it.id == id }) {
            throw ApiException(ApiErrorCode.CARD_NOT_FOUND, "Карта не найдена")
        }
        val deletedSubscriptions = subscriptions.removeSubscriptionsOfCard(id)
        MockCards.remove(id)
        return deletedSubscriptions
    }

    override suspend fun getAvailableCards(): List<BankCard> {
        simulateLatency()
        fail(OP_AVAILABLE)
        return MockCards.available()
    }

    override suspend fun linkCard(id: String): LinkedCard {
        simulateLatency()
        fail(OP_LINK)
        val card = MockCards.takeAvailable(id)
            ?: throw ApiException(ApiErrorCode.CARD_NOT_FOUND, "Карта не найдена")
        MockCards.add(card)
        return LinkedCard(card = card, foundSubscriptions = 0)
    }

    private fun fail(operation: String) {
        failWith(operation)?.let { throw it }
    }

    private companion object {
        const val OP_LIST = "cards"
        const val OP_ADD = "card_add"
        const val OP_DELETE = "card_delete"
        const val OP_AVAILABLE = "card_available"
        const val OP_LINK = "card_link"
        const val MAX_CARDS = 20
        val LAST4_REGEX = Regex("^\\d{4}$")
    }
}