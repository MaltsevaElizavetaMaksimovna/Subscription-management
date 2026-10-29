package com.example.mobile.subscriptions.data.repository

import com.example.mobile.subscriptions.domain.model.SubscriptionDTO
import com.example.mobile.subscriptions.domain.model.SubscriptionState
import com.example.mobile.subscriptions.domain.model.SubscriptionStatus
import com.example.mobile.subscriptions.domain.repository.SubscriptionRepository
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.update

enum class SubscriptionAction(val path: String) {
    CONFIRM("confirm"),
    HIDE("hide"),
    REJECT("reject"),
    RESTORE("restore")
}

abstract class CachingSubscriptionRepository : SubscriptionRepository {

    private val _subscriptions = MutableStateFlow<List<SubscriptionDTO>?>(null)
    final override val subscriptions: StateFlow<List<SubscriptionDTO>?> = _subscriptions.asStateFlow()

    protected abstract suspend fun fetchAll(): List<SubscriptionDTO>

    protected abstract suspend fun fetchOne(id: String): SubscriptionDTO

    protected abstract suspend fun send(id: String, action: SubscriptionAction): SubscriptionDTO

    final override suspend fun refresh() {
        _subscriptions.value = fetchAll()
    }

    final override suspend fun getSubscription(id: String): SubscriptionDTO =
        fetchOne(id).also(::replace)

    final override suspend fun confirm(id: String) {
        replace(send(id, SubscriptionAction.CONFIRM))
    }

    final override suspend fun restore(id: String) {
        replace(send(id, SubscriptionAction.RESTORE))
    }

    final override suspend fun hide(id: String) = optimistic(id, SubscriptionAction.HIDE) {
        it.copy(status = SubscriptionStatus.HIDDEN, state = SubscriptionState.HIDDEN, previousState = it.state)
    }

    final override suspend fun reject(id: String) = optimistic(id, SubscriptionAction.REJECT) {
        it.copy(status = SubscriptionStatus.REJECTED, state = SubscriptionState.REJECTED, previousState = it.state)
    }

    final override fun clear() {
        _subscriptions.value = null
    }

    private suspend fun optimistic(
        id: String,
        action: SubscriptionAction,
        change: (SubscriptionDTO) -> SubscriptionDTO
    ) {
        val before = _subscriptions.value?.firstOrNull { it.id == id }
        if (before != null) replace(change(before))
        try {
            replace(send(id, action))
        } catch (e: Exception) {
            if (before != null) replace(before)
            throw e
        }
    }

    private fun replace(updated: SubscriptionDTO) {
        _subscriptions.update { list -> list?.map { if (it.id == updated.id) updated else it } }
    }
}
