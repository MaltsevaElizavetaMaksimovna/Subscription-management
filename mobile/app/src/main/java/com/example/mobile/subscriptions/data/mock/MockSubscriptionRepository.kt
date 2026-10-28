package com.example.mobile.subscriptions.data.mock

import com.example.mobile.subscriptions.data.remote.dto.CadenceDto
import com.example.mobile.subscriptions.data.remote.dto.SubscriptionDto
import com.example.mobile.subscriptions.data.remote.dto.SubscriptionStateDto
import com.example.mobile.subscriptions.data.remote.dto.SubscriptionStatusDto
import com.example.mobile.subscriptions.data.remote.dto.stateType
import com.example.mobile.subscriptions.data.remote.mapper.toUi
import com.example.mobile.subscriptions.domain.model.SubscriptionDTO
import com.example.mobile.subscriptions.domain.model.SubscriptionStatus
import com.example.mobile.subscriptions.domain.repository.SubscriptionRepository

/**
 * Мок-репозиторий хранит данные в том же виде, в каком их отдаёт сервер (SubscriptionDto), и ведёт себя как сервер:
 * переходы состояний, предыдущее состояние, ошибки при недопустимом переходе.
 * Экраны получают те же SubscriptionDTO, что и раньше, через маппер. Настоящий репозиторий будет отличаться
 * только тем, что берёт SubscriptionDto из сети.
 *
 * [simulateLatency] — необязательная задержка для имитации сети, например `{ delay(300) }`.
 * По умолчанию ответы мгновенные, как и раньше.
 */
class MockSubscriptionRepository(
    private val simulateLatency: suspend () -> Unit = {}
) : SubscriptionRepository {

    private var store: List<SubscriptionDto>? = null
    private fun data(userId: String = "demo"): List<SubscriptionDto> =
        store ?: mockData(userId).also { store = it }

    override suspend fun getSubscriptions(userId: String): List<SubscriptionDTO> {
        simulateLatency()
        return data(userId).toUi()
    }

    override suspend fun getSubscription(id: String): SubscriptionDTO {
        simulateLatency()
        return find(id).toUi()
    }

    override suspend fun updateSubscriptionStatus(id: String, status: SubscriptionStatus) {
        when (status) {
            SubscriptionStatus.HIDDEN -> hide(id)
            SubscriptionStatus.REJECTED -> reject(id)
            SubscriptionStatus.PAID,
            SubscriptionStatus.UPCOMING,
            SubscriptionStatus.TRIAL,
            SubscriptionStatus.SKIPPED -> when (find(id).stateType) {
                SubscriptionStateDto.PENDING -> confirmSubscription(id)
                SubscriptionStateDto.HIDDEN, SubscriptionStateDto.REJECTED -> restoreSubscription(id)
                else -> Unit // уже активная
            }

            SubscriptionStatus.SUGGESTED ->
                throw IllegalArgumentException("Статус SUGGESTED задаёт сервер")
        }
    }

    override suspend fun confirmSubscription(id: String) {
        simulateLatency()
        change(id, allowedFrom = setOf(SubscriptionStateDto.PENDING)) {
            it.copy(state = SubscriptionStateDto.ACTIVE.value, previous_state = null)
        }
    }

    override suspend fun restoreSubscription(id: String) {
        simulateLatency()
        change(
            id,
            allowedFrom = setOf(SubscriptionStateDto.HIDDEN, SubscriptionStateDto.REJECTED)
        ) {
            it.copy(
                state = it.previous_state ?: SubscriptionStateDto.ACTIVE.value,
                previous_state = null
            )
        }
    }

    // Скрыть можно только активную подписку: находку скрыть нельзя (как на сервере, INVALID_STATE_TRANSITION)
    private suspend fun hide(id: String) {
        simulateLatency()
        change(id, allowedFrom = setOf(SubscriptionStateDto.ACTIVE)) {
            it.copy(state = SubscriptionStateDto.HIDDEN.value, previous_state = it.state)
        }
    }

    private suspend fun reject(id: String) {
        simulateLatency()
        change(id, allowedFrom = setOf(SubscriptionStateDto.ACTIVE, SubscriptionStateDto.PENDING)) {
            it.copy(state = SubscriptionStateDto.REJECTED.value, previous_state = it.state)
        }
    }

    private fun find(id: String): SubscriptionDto =
        data().firstOrNull { it.id == id }
            ?: throw NoSuchElementException("SUBSCRIPTION_NOT_FOUND: $id")

    private fun change(
        id: String,
        allowedFrom: Set<SubscriptionStateDto>,
        transform: (SubscriptionDto) -> SubscriptionDto
    ) {
        val current = find(id)
        check(current.stateType in allowedFrom) {
            "INVALID_STATE_TRANSITION: из состояния ${current.state}"
        }
        store = data().map { if (it.id == id) transform(it) else it }
    }

    // Статусы (status) заданы как снимок на начало октября 2026, как в макете; настоящий сервер считает их на каждый запрос
    private fun mockData(userId: String): List<SubscriptionDto> = listOf(
        sub(
            id = "1",
            userId = userId,
            name = "Подкасты Pro",
            status = SubscriptionStatusDto.UPCOMING,
            amount = 100.0,
            cadence = CadenceDto.WEEKLY,
            confidence = 0.98,
            next = "2026-10-07",
            first = "2024-05-07",
            last = "2026-09-30",
            card = "9082",
            explanation = "Стабильный интервал 7 дней, сумма без изменений"
        ),
        sub(
            id = "2",
            userId = userId,
            name = "ИгроПасс",
            status = SubscriptionStatusDto.TRIAL,
            amount = 699.0,
            cadence = CadenceDto.MONTHLY,
            confidence = 0.84,
            next = "2026-10-14",
            first = "2026-09-14",
            last = "2026-09-14",
            card = "9082",
            trial = true,
            explanation = "Пробный период заканчивается 14 октября"
        ),
        sub(
            id = "3",
            userId = userId,
            name = "КиноМир",
            status = SubscriptionStatusDto.UPCOMING,
            amount = 919.0,
            previous = 799.0,
            cadence = CadenceDto.MONTHLY,
            confidence = 0.86,
            next = "2026-10-12",
            first = "2026-05-12",
            last = "2026-09-12",
            card = "4417",
            explanation = "Интервал ~30 дней, цена выросла с 799 до 919 ₽"
        ),
        sub(
            id = "4",
            userId = userId,
            name = "Учись онлайн",
            status = SubscriptionStatusDto.UPCOMING,
            amount = 1490.0,
            cadence = CadenceDto.YEARLY,
            confidence = 0.9,
            next = "2026-10-20",
            first = "2025-10-20",
            last = "2025-10-20",
            card = "4417",
            explanation = "Ежегодный платёж, интервал 365 дней"
        ),
        sub(
            id = "5",
            userId = userId,
            name = "Читалка",
            state = SubscriptionStateDto.PENDING,
            status = SubscriptionStatusDto.UPCOMING,
            amount = 292.0,
            cadence = CadenceDto.MONTHLY,
            confidence = 0.4,
            next = "2026-10-25",
            first = "2026-05-25",
            last = "2026-09-25",
            card = "9082",
            explanation = "5 платежей за 5 месяцев, сумма почти не меняется"
        ),
        sub(
            id = "6",
            userId = userId,
            name = "Музыка+",
            status = SubscriptionStatusDto.PAID,
            amount = 450.0,
            cadence = CadenceDto.MONTHLY,
            confidence = 0.97,
            next = "2026-11-01",
            first = "2025-03-01",
            last = "2026-10-01",
            card = "4417",
            explanation = "Стабильный интервал 30 дней, сумма без изменений"
        ),
        sub(
            id = "7",
            userId = userId,
            name = "ОблакоБокс",
            status = SubscriptionStatusDto.PAID,
            amount = 750.0,
            cadence = CadenceDto.MONTHLY,
            confidence = 0.98,
            next = "2026-11-03",
            first = "2026-05-03",
            last = "2026-10-03",
            card = "4417",
            explanation = "6 платежей, интервал 30 дней, сумма без изменений"
        )
    )

    private fun sub(
        id: String,
        userId: String,
        name: String,
        state: SubscriptionStateDto = SubscriptionStateDto.ACTIVE,
        status: SubscriptionStatusDto,
        amount: Double,
        previous: Double? = null,
        cadence: CadenceDto,
        confidence: Double,
        next: String,
        first: String,
        last: String,
        card: String,
        trial: Boolean = false,
        explanation: String
    ) = SubscriptionDto(
        id = id,
        user_id = userId,
        merchant_name = name,
        status = status.value,
        state = state.value,
        amount = amount,
        previous_amount = previous,
        currency = "RUB",
        cadence = cadence.value,
        confidence_score = confidence,
        next_expected_date = next,
        first_seen_date = first,
        last_seen_date = last,
        card_last4 = card,
        is_trial = trial,
        is_manual = false,
        explanation = explanation
    )
}