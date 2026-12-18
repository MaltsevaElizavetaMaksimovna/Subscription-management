package com.example.mobile.subscriptions.data.repository

import com.example.mobile.subscriptions.data.remote.api.SubscriptionApi
import com.example.mobile.subscriptions.data.remote.dto.ApiErrorCode
import com.example.mobile.subscriptions.data.remote.dto.SubscriptionDto
import com.example.mobile.subscriptions.data.remote.mapper.toDomain
import com.example.mobile.subscriptions.data.remote.mapper.toDomainOrNull
import com.example.mobile.subscriptions.data.remote.mapper.toRequest
import com.example.mobile.subscriptions.data.remote.mapper.toUpdateRequest
import com.example.mobile.subscriptions.data.remote.mapper.toUi
import com.example.mobile.subscriptions.data.remote.requireData
import com.example.mobile.subscriptions.data.remote.safeCall
import com.example.mobile.subscriptions.domain.error.ApiException
import com.example.mobile.subscriptions.domain.model.CreateResult
import com.example.mobile.subscriptions.domain.model.HistoryItem
import com.example.mobile.subscriptions.domain.model.MonthHistory
import com.example.mobile.subscriptions.domain.model.NewSubscription
import com.example.mobile.subscriptions.domain.model.SubscriptionDTO
import com.example.mobile.subscriptions.domain.model.Transaction
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.async
import kotlinx.coroutines.coroutineScope
import retrofit2.HttpException
import java.time.YearMonth

class RemoteSubscriptionRepository(
    private val api: SubscriptionApi
) : CachingSubscriptionRepository() {

    override suspend fun fetchAll(): List<SubscriptionDTO> {
        val all = mutableListOf<SubscriptionDto>()
        var offset = 0
        while (true) {
            val page = safeCall { api.getSubscriptionsWithHistory(limit = PAGE_SIZE, offset = offset) }
                .requireData()
            all += page
            if (page.size < PAGE_SIZE) break
            offset += PAGE_SIZE
        }
        return all.toUi()
    }

    override suspend fun fetchOne(id: String): SubscriptionDTO = coroutineScope {
        val subscription = async { safeCall { api.getSubscription(id) }.requireData() }
        val history = async {
            try {
                safeCall { api.getHistory(id) }.requireData()
            } catch (e: CancellationException) {
                throw e
            } catch (e: Exception) {
                null
            }
        }
        subscription.await().copy(history = history.await()).toUi()
    }

    override suspend fun send(id: String, action: SubscriptionAction): SubscriptionDTO =
        safeCall { api.act(id, action.path) }.requireData().toUi()

    override suspend fun getMonthHistory(month: YearMonth): MonthHistory =
        safeCall { api.getMonthHistory(month.toString()) }.requireData().toDomain()

    override suspend fun getHistory(id: String): List<HistoryItem> =
        safeCall { api.getHistory(id) }.requireData().map { it.toDomain() }

    override suspend fun getTransactions(id: String): List<Transaction> =
        safeCall { api.getTransactions(id) }.requireData().mapNotNull { it.toDomainOrNull() }

    override suspend fun submitCreate(subscription: NewSubscription): CreateResult {
        val response = safeCall {
            api.createSubscription(subscription.toRequest())
                .also { if (!it.isSuccessful) throw HttpException(it) }
        }
        val created = response.body()?.data?.toUi()
            ?: throw ApiException(ApiErrorCode.INTERNAL, "Пустой ответ сервера")
        return if (response.code() == 200) CreateResult.Merged(created) else CreateResult.Created(created)
    }

    override suspend fun submitUpdate(
        original: SubscriptionDTO,
        edited: SubscriptionDTO
    ): SubscriptionDTO? {
        val request = edited.toUpdateRequest(original) ?: return null
        return safeCall { api.updateSubscription(original.id, request) }.requireData().toUi()
    }

    private companion object {
        const val PAGE_SIZE = 200
    }
}