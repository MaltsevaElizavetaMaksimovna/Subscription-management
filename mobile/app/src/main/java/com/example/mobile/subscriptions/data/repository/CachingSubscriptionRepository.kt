package com.example.mobile.subscriptions.data.repository

import com.example.mobile.subscriptions.domain.model.CreateResult
import com.example.mobile.subscriptions.domain.model.NewSubscription
import com.example.mobile.subscriptions.domain.model.SubscriptionDTO
import com.example.mobile.subscriptions.domain.model.SubscriptionState
import com.example.mobile.subscriptions.domain.model.SubscriptionStatus
import com.example.mobile.subscriptions.domain.repository.SubscriptionRepository
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.sync.Mutex
import kotlinx.coroutines.sync.withLock
import java.util.concurrent.atomic.AtomicInteger

enum class SubscriptionAction(val path: String) {
    CONFIRM("confirm"),
    HIDE("hide"),
    REJECT("reject"),
    RESTORE("restore")
}

abstract class CachingSubscriptionRepository : SubscriptionRepository {

    private val _subscriptions = MutableStateFlow<List<SubscriptionDTO>?>(null)
    final override val subscriptions: StateFlow<List<SubscriptionDTO>?> =
        _subscriptions.asStateFlow()

    private val loadMutex = Mutex()

    private val generation = AtomicInteger(0)

    protected abstract suspend fun fetchAll(): List<SubscriptionDTO>

    protected abstract suspend fun fetchOne(id: String): SubscriptionDTO

    protected abstract suspend fun send(id: String, action: SubscriptionAction): SubscriptionDTO

    protected abstract suspend fun submitCreate(subscription: NewSubscription): CreateResult

    protected abstract suspend fun submitUpdate(
        original: SubscriptionDTO,
        edited: SubscriptionDTO
    ): SubscriptionDTO?

    final override suspend fun ensureLoaded() {
        loadMutex.withLock {
            if (_subscriptions.value == null) load()
        }
    }

    final override suspend fun refresh() {
        loadMutex.withLock { load() }
    }

    final override suspend fun getSubscription(id: String): SubscriptionDTO =
        fetchOne(id).also(::replace)

    final override suspend fun confirm(id: String) {
        replace(send(id, SubscriptionAction.CONFIRM))
    }

    final override suspend fun restore(id: String) {
        replace(send(id, SubscriptionAction.RESTORE))
    }

    final override suspend fun create(subscription: NewSubscription): CreateResult =
        submitCreate(subscription).also { upsert(it.subscription) }

    final override suspend fun update(original: SubscriptionDTO, edited: SubscriptionDTO) {
        submitUpdate(original, edited)?.let(::replace)
    }

    final override suspend fun hide(id: String) = optimistic(id, SubscriptionAction.HIDE) {
        it.copy(
            status = SubscriptionStatus.HIDDEN,
            state = SubscriptionState.HIDDEN,
            previousState = it.state
        )
    }

    final override suspend fun reject(id: String) = optimistic(id, SubscriptionAction.REJECT) {
        it.copy(
            status = SubscriptionStatus.REJECTED,
            state = SubscriptionState.REJECTED,
            previousState = it.state
        )
    }

    final override fun clear() {
        generation.incrementAndGet()
        _subscriptions.value = null
    }

    private suspend fun load() {
        val startedAt = generation.get()
        val loaded = fetchAll()
        if (startedAt == generation.get()) _subscriptions.value = loaded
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
        _subscriptions.update { list ->
            list?.map { old ->
                if (old.id == updated.id) updated.copy(history = updated.history ?: old.history) else old
            }
        }
    }

    private fun upsert(item: SubscriptionDTO) {
        _subscriptions.update { list ->
            when {
                list == null -> null
                list.any { it.id == item.id } -> list.map { if (it.id == item.id) item else it }
                else -> list + item
            }
        }
    }
}