package com.example.mobile.subscriptions.domain.repository

import com.example.mobile.subscriptions.domain.model.CreateResult
import com.example.mobile.subscriptions.domain.model.HistoryItem
import com.example.mobile.subscriptions.domain.model.MonthHistory
import com.example.mobile.subscriptions.domain.model.NewSubscription
import com.example.mobile.subscriptions.domain.model.SubscriptionDTO
import com.example.mobile.subscriptions.domain.model.Transaction
import kotlinx.coroutines.flow.StateFlow
import java.time.YearMonth

interface SubscriptionRepository {

    val subscriptions: StateFlow<List<SubscriptionDTO>?>

    suspend fun ensureLoaded()

    suspend fun refresh()

    suspend fun getSubscription(id: String): SubscriptionDTO

    suspend fun confirm(id: String)

    suspend fun hide(id: String)

    suspend fun reject(id: String)

    suspend fun restore(id: String)

    suspend fun create(subscription: NewSubscription): CreateResult

    suspend fun update(original: SubscriptionDTO, edited: SubscriptionDTO)

    suspend fun getMonthHistory(month: YearMonth): MonthHistory

    suspend fun getHistory(id: String): List<HistoryItem>

    suspend fun getTransactions(id: String): List<Transaction>

    fun clear()
}