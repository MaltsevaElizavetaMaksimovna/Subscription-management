package com.example.mobile.subscriptions.data.mock

import com.example.mobile.subscriptions.data.remote.dto.ApiErrorCode
import com.example.mobile.subscriptions.data.remote.dto.CadenceDto
import com.example.mobile.subscriptions.data.remote.dto.NotificationDto
import com.example.mobile.subscriptions.data.remote.dto.NotificationTypeDto
import com.example.mobile.subscriptions.data.remote.mapper.toDomainOrNull
import com.example.mobile.subscriptions.data.repository.CachingNotificationRepository
import com.example.mobile.subscriptions.domain.error.ApiException
import com.example.mobile.subscriptions.domain.model.Notification
import com.example.mobile.subscriptions.domain.time.AppClock
import com.example.mobile.subscriptions.domain.time.UtcClock
import java.time.ZoneOffset

class MockNotificationRepository(
    private val clock: AppClock = UtcClock,
    private val failWith: (operation: String) -> ApiException? = { null },
    private val simulateLatency: suspend () -> Unit = {}
) : CachingNotificationRepository() {

    private var store: List<NotificationDto>? = null

    override suspend fun fetchAll(): List<Notification> {
        simulateLatency()
        fail(OP_LIST)
        return data().mapNotNull { it.toDomainOrNull() }
    }

    override suspend fun sendRead(id: String): Notification {
        simulateLatency()
        fail(OP_READ)
        val current = data().firstOrNull { it.id == id } ?: throw notFound()
        val updated = current.copy(is_read = true)
        store = data().map { if (it.id == id) updated else it }
        return updated.toDomainOrNull() ?: throw notFound()
    }

    override suspend fun sendReadAll() {
        simulateLatency()
        fail(OP_READ_ALL)
        store = data().map { it.copy(is_read = true) }
    }

    private fun data(): List<NotificationDto> = store ?: seed().also { store = it }

    private fun notFound() =
        ApiException(ApiErrorCode.NOTIFICATION_NOT_FOUND, "Уведомление не найдено")

    private fun fail(operation: String) {
        failWith(operation)?.let { throw it }
    }

    private fun seed(): List<NotificationDto> {
        val today = clock.today()

        fun created(daysAgo: Long, hour: Int, minute: Int): String =
            today.minusDays(daysAgo).atTime(hour, minute).toInstant(ZoneOffset.UTC).toString()

        return listOf(
            NotificationDto(
                id = "n1", user_id = USER_ID, subscription_id = "5",
                type = NotificationTypeDto.NEW_FINDING.value,
                title = "Читалка", amount = 292.0, cadence = CadenceDto.MONTHLY.value,
                created_at = created(0, 14, 20), is_read = false
            ),
            NotificationDto(
                id = "n2", user_id = USER_ID, subscription_id = "1",
                type = NotificationTypeDto.UPCOMING_CHARGE.value,
                title = "Подкасты Pro", amount = 100.0, cadence = CadenceDto.WEEKLY.value,
                event_date = today.plusDays(2).toString(),
                created_at = created(0, 9, 15), is_read = false
            ),
            NotificationDto(
                id = "n3", user_id = USER_ID, subscription_id = "2",
                type = NotificationTypeDto.TRIAL_ENDING.value,
                title = "ИгроПасс", amount = 699.0, cadence = CadenceDto.MONTHLY.value,
                event_date = today.plusDays(9).toString(),
                created_at = created(2, 10, 0), is_read = true
            ),
            NotificationDto(
                id = "n4", user_id = USER_ID, subscription_id = "3",
                type = NotificationTypeDto.PRICE_INCREASED.value,
                title = "КиноМир", previous_amount = 799.0, amount = 919.0,
                cadence = CadenceDto.MONTHLY.value,
                created_at = created(23, 12, 0), is_read = true
            ),
            NotificationDto(
                id = "n5", user_id = USER_ID, subscription_id = "3",
                type = NotificationTypeDto.MISSED_CHARGE.value,
                title = "КиноМир", cadence = CadenceDto.MONTHLY.value,
                event_date = today.minusDays(54).toString(),
                created_at = created(54, 12, 0), is_read = true
            ),
            NotificationDto(
                id = "n6", user_id = USER_ID, subscription_id = "3",
                type = NotificationTypeDto.REFUND.value,
                title = "КиноМир", amount = 799.0, card_last4 = "4417",
                created_at = created(83, 11, 30), is_read = true
            )
        )
    }

    private companion object {
        const val USER_ID = "demo"
        const val OP_LIST = "notifications"
        const val OP_READ = "notification_read"
        const val OP_READ_ALL = "notifications_read_all"
    }
}