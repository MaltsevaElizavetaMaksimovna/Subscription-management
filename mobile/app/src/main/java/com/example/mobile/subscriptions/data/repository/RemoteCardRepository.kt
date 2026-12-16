package com.example.mobile.subscriptions.data.repository

import com.example.mobile.subscriptions.data.remote.api.CardApi
import com.example.mobile.subscriptions.data.remote.dto.DetectionRunRequest
import com.example.mobile.subscriptions.data.remote.dto.DetectionStatusDto
import com.example.mobile.subscriptions.data.remote.dto.statusType
import com.example.mobile.subscriptions.data.remote.mapper.toDomain
import com.example.mobile.subscriptions.data.remote.mapper.toRequest
import com.example.mobile.subscriptions.data.remote.requireData
import com.example.mobile.subscriptions.data.remote.safeCall
import com.example.mobile.subscriptions.domain.model.BankCard
import com.example.mobile.subscriptions.domain.model.LinkedCard
import com.example.mobile.subscriptions.domain.model.NewCard
import com.example.mobile.subscriptions.domain.repository.CardRepository
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.delay
import retrofit2.HttpException

class RemoteCardRepository(
    private val api: CardApi
) : CardRepository {

    override suspend fun getCards(includeInactive: Boolean): List<BankCard> =
        safeCall { api.getCards(includeInactive) }
            .requireData()
            .map { it.toDomain() }

    override suspend fun addCard(card: NewCard): BankCard =
        safeCall { api.createCard(card.toRequest()) }
            .requireData()
            .toDomain()

    override suspend fun deleteCard(id: String): Int {
        val response = safeCall {
            api.deleteCard(id).also { if (!it.isSuccessful) throw HttpException(it) }
        }
        return response.body()?.data?.deleted_subscriptions ?: 0
    }

    override suspend fun getAvailableCards(): List<BankCard> =
        safeCall { api.getAvailableCards() }
            .requireData()
            .map { it.toDomain() }

    override suspend fun linkCard(id: String): LinkedCard {
        val linked = safeCall { api.linkCard(id) }.requireData()
        val searchStarted = linked.detection != null || startDetection(linked.card.id)
        return LinkedCard(
            card = linked.card.toDomain(),
            foundSubscriptions = if (searchStarted) awaitDetection() else null
        )
    }

    private suspend fun startDetection(cardId: String): Boolean =
        try {
            safeCall { api.runDetection(DetectionRunRequest(card_id = cardId)) }
            true
        } catch (e: CancellationException) {
            throw e
        } catch (e: Exception) {
            false
        }

    private suspend fun awaitDetection(): Int? =
        try {
            repeat(MAX_POLLS) {
                val run = safeCall { api.getDetectionStatus() }.data
                if (run != null) {
                    when (run.statusType) {
                        DetectionStatusDto.DONE -> return run.found ?: 0
                        DetectionStatusDto.FAILED -> return null
                        else -> Unit
                    }
                }
                delay(POLL_DELAY_MS)
            }
            null
        } catch (e: CancellationException) {
            throw e
        } catch (e: Exception) {
            null
        }

    private companion object {
        const val MAX_POLLS = 30
        const val POLL_DELAY_MS = 2_000L
    }
}