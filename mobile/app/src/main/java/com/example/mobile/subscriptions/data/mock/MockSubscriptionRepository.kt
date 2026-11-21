package com.example.mobile.subscriptions.data.mock

import com.example.mobile.subscriptions.data.remote.dto.ApiErrorCode
import com.example.mobile.subscriptions.data.remote.dto.CadenceDto
import com.example.mobile.subscriptions.data.remote.dto.HistoryItemDto
import com.example.mobile.subscriptions.data.remote.dto.HistorySourceDto
import com.example.mobile.subscriptions.data.remote.dto.MonthHistoryDto
import com.example.mobile.subscriptions.data.remote.dto.MonthHistoryItemDto
import com.example.mobile.subscriptions.data.remote.dto.MonthSummaryDto
import com.example.mobile.subscriptions.data.remote.dto.SubscriptionDto
import com.example.mobile.subscriptions.data.remote.dto.SubscriptionStateDto
import com.example.mobile.subscriptions.data.remote.dto.SubscriptionStatusDto
import com.example.mobile.subscriptions.data.remote.dto.TransactionDto
import com.example.mobile.subscriptions.data.remote.dto.TransactionStatusDto
import com.example.mobile.subscriptions.data.remote.dto.TransactionTypeDto
import com.example.mobile.subscriptions.data.remote.dto.displayTitle
import com.example.mobile.subscriptions.data.remote.dto.sourceType
import com.example.mobile.subscriptions.data.remote.dto.stateType
import com.example.mobile.subscriptions.data.remote.dto.toLocalDate
import com.example.mobile.subscriptions.data.remote.mapper.toDomain
import com.example.mobile.subscriptions.data.remote.mapper.toDomainOrNull
import com.example.mobile.subscriptions.data.remote.mapper.toRequest
import com.example.mobile.subscriptions.data.remote.mapper.toUi
import com.example.mobile.subscriptions.data.remote.mapper.toUpdateRequest
import com.example.mobile.subscriptions.data.repository.CachingSubscriptionRepository
import com.example.mobile.subscriptions.data.repository.SubscriptionAction
import com.example.mobile.subscriptions.domain.error.ApiException
import com.example.mobile.subscriptions.domain.model.CreateResult
import com.example.mobile.subscriptions.domain.model.DEFAULT_CURRENCY
import com.example.mobile.subscriptions.domain.model.HistoryItem
import com.example.mobile.subscriptions.domain.model.MonthHistory
import com.example.mobile.subscriptions.domain.model.NewSubscription
import com.example.mobile.subscriptions.domain.model.OVERDUE_GRACE_DAYS
import com.example.mobile.subscriptions.domain.model.SubscriptionDTO
import com.example.mobile.subscriptions.domain.model.Transaction
import com.example.mobile.subscriptions.domain.model.chargeDatesIn
import com.example.mobile.subscriptions.domain.model.isChargedAround
import com.example.mobile.subscriptions.domain.model.sumMoney
import com.example.mobile.subscriptions.domain.time.AppClock
import com.example.mobile.subscriptions.domain.time.UtcClock
import java.math.BigDecimal
import java.time.LocalDate
import java.time.YearMonth
import java.util.UUID

class MockSubscriptionRepository(
    private val clock: AppClock = UtcClock,
    private val failWith: (operation: String) -> ApiException? = { null },
    private val simulateLatency: suspend () -> Unit = {}
) : CachingSubscriptionRepository() {

    private var store: List<SubscriptionDto>? = null
    private var historyStore: Map<String, List<HistoryItemDto>> = emptyMap()
    private var refundStore: Map<String, List<TransactionDto>> = emptyMap()


    override suspend fun fetchAll(): List<SubscriptionDTO> {
        simulateLatency()
        fail(OP_LIST)
        val today = clock.today()
        return data().map { it.withStatus(today).toUi() }
    }

    override suspend fun fetchOne(id: String): SubscriptionDTO {
        simulateLatency()
        fail(OP_ONE)
        val dto = find(id).withStatus(clock.today())
        return dto.copy(history = historyStore[id].orEmpty()).toUi()
    }

    override suspend fun send(id: String, action: SubscriptionAction): SubscriptionDTO {
        simulateLatency()
        fail(action.path)
        val current = find(id)
        val updated = when (action) {
            SubscriptionAction.CONFIRM ->
                current.moveFrom(SubscriptionStateDto.PENDING) {
                    it.copy(state = SubscriptionStateDto.ACTIVE.value, previous_state = null)
                }

            SubscriptionAction.HIDE ->
                current.moveFrom(SubscriptionStateDto.ACTIVE) {
                    it.copy(state = SubscriptionStateDto.HIDDEN.value, previous_state = it.state)
                }

            SubscriptionAction.REJECT ->
                current.moveFrom(SubscriptionStateDto.ACTIVE, SubscriptionStateDto.PENDING) {
                    it.copy(state = SubscriptionStateDto.REJECTED.value, previous_state = it.state)
                }

            SubscriptionAction.RESTORE ->
                current.moveFrom(SubscriptionStateDto.HIDDEN, SubscriptionStateDto.REJECTED) {
                    it.copy(
                        state = it.previous_state ?: SubscriptionStateDto.ACTIVE.value,
                        previous_state = null
                    )
                }
        }
        store = data().map { if (it.id == id) updated else it }
        return updated.withStatus(clock.today()).toUi()
    }

    override suspend fun getMonthHistory(month: YearMonth): MonthHistory {
        simulateLatency()
        fail(OP_HISTORY)
        val today = clock.today()

        val items = mutableListOf<MonthHistoryItemDto>()
        val spent = mutableListOf<Double>()
        val overdue = mutableListOf<Double>()
        val upcoming = mutableListOf<Double>()

        for (dto in data().filter { it.stateType == SubscriptionStateDto.ACTIVE }) {
            val sub = dto.withStatus(today).toUi()
            val facts = historyStore[dto.id].orEmpty()
                .filter { it.sourceType != HistorySourceDto.CORRECTED }
            val factDates = facts.map { it.charged_at.toLocalDate() }

            facts.filter { YearMonth.from(it.charged_at.toLocalDate()) == month }.forEach { fact ->
                items += MonthHistoryItemDto(
                    id = fact.id,
                    subscription_id = dto.id,
                    title = dto.displayTitle,
                    kind = "charged",
                    date = fact.charged_at,
                    amount = fact.amount,
                    currency = fact.currency,
                    card_last4 = dto.card_last4
                )
                spent += fact.amount
            }

            for (date in sub.chargeDatesIn(month)) {
                if (isChargedAround(date, factDates)) continue
                if (date.isBefore(today.minusDays(OVERDUE_GRACE_DAYS))) {
                    items += MonthHistoryItemDto(
                        id = null,
                        subscription_id = dto.id,
                        title = dto.displayTitle,
                        kind = "overdue",
                        date = date.toString(),
                        amount = dto.amount,
                        currency = dto.currency,
                        card_last4 = dto.card_last4
                    )
                    overdue += dto.amount
                } else {
                    upcoming += dto.amount
                }
            }
        }

        return MonthHistoryDto(
            month = month.toString(),
            items = items.sortedBy { it.date },
            summary = listOf(
                MonthSummaryDto(
                    DEFAULT_CURRENCY,
                    spent.sumMoney(),
                    upcoming.sumMoney(),
                    overdue.sumMoney()
                )
            )
        ).toDomain()
    }

    override suspend fun getHistory(id: String): List<HistoryItem> {
        simulateLatency()
        fail(OP_SUBSCRIPTION_HISTORY)
        find(id)
        return historyStore[id].orEmpty().map { it.toDomain() }
    }

    override suspend fun getTransactions(id: String): List<Transaction> {
        simulateLatency()
        fail(OP_TRANSACTIONS)
        val dto = find(id)

        val debits = historyStore[id].orEmpty()
            .filter { it.sourceType != HistorySourceDto.CORRECTED }
            .map { item ->
                TransactionDto(
                    id = item.transaction_id ?: "t-${item.id}",
                    card_id = item.card_id.orEmpty(),
                    merchant_name = dto.merchant_name.uppercase(),
                    amount = item.amount,
                    currency = item.currency,
                    transaction_date = item.charged_at,
                    transaction_type = TransactionTypeDto.DEBIT.value,
                    status = TransactionStatusDto.COMPLETED.value,
                    category = null,
                    is_synthetic = true,
                    created_at = "${item.charged_at}T09:00:00Z"
                )
            }

        return (debits + refundStore[id].orEmpty())
            .sortedByDescending { it.transaction_date }
            .mapNotNull { it.toDomainOrNull() }
    }

    override suspend fun submitCreate(subscription: NewSubscription): CreateResult {
        simulateLatency()
        fail(OP_CREATE)

        val request = subscription.toRequest()
        val name = request.merchant_name.trim()

        val errors = linkedMapOf<String, String>()
        if (name.isEmpty() || name.length > MAX_NAME_LENGTH) {
            errors["merchant_name"] = "название должно быть от 1 до $MAX_NAME_LENGTH символов"
        }
        amountError(request.amount)?.let { errors["amount"] = it }
        if (errors.isNotEmpty()) throw validationError(errors)

        val card = request.card_id?.let(::findCard)
        val today = clock.today()

        val existing = data().firstOrNull {
            it.merchant_name.trim().equals(name, ignoreCase = true) && it.cadence == request.cadence
        }

        val base = existing ?: SubscriptionDto(
            id = UUID.randomUUID().toString(),
            user_id = USER_ID,
            merchant_name = name,
            status = SubscriptionStatusDto.PAID.value,
            state = SubscriptionStateDto.ACTIVE.value,
            amount = request.amount,
            currency = request.currency ?: DEFAULT_CURRENCY,
            cadence = request.cadence,
            confidence_score = 1.0,
            next_expected_date = request.next_expected_date,
            first_seen_date = today.toString(),
            last_seen_date = today.toString(),
            card_last4 = "",
            is_trial = false,
            is_manual = true,
            explanation = ""
        )

        val saved = base.copy(
            title = request.title ?: base.title,
            amount = request.amount,
            next_expected_date = request.next_expected_date,
            state = SubscriptionStateDto.ACTIVE.value,
            previous_state = null,
            confidence_score = 1.0,
            is_manual = true,
            is_trial = request.is_trial ?: base.is_trial,
            card_id = card?.id ?: base.card_id,
            card_last4 = card?.last4 ?: base.card_last4,
            explanation = request.explanation ?: base.explanation
        )

        val record = HistoryItemDto(
            id = "h-m-${UUID.randomUUID()}",
            subscription_id = saved.id,
            transaction_id = null,
            card_id = saved.card_id,
            amount = saved.amount,
            currency = saved.currency,
            charged_at = today.toString(),
            source = HistorySourceDto.MANUAL.value
        )
        historyStore = historyStore + (saved.id to (historyStore[saved.id].orEmpty() + record))
        store = if (existing != null) {
            data().map { if (it.id == saved.id) saved else it }
        } else {
            data() + saved
        }

        val result = saved.withStatus(today).toUi()
        return if (existing != null) CreateResult.Merged(result) else CreateResult.Created(result)
    }

    override suspend fun submitUpdate(
        original: SubscriptionDTO,
        edited: SubscriptionDTO
    ): SubscriptionDTO? {
        simulateLatency()
        fail(OP_UPDATE)

        val request = edited.toUpdateRequest(original) ?: return null
        val current = find(original.id)

        val errors = linkedMapOf<String, String>()
        request.amount?.let(::amountError)?.let { errors["amount"] = it }
        request.title?.let {
            if (it.isBlank() || it.length > MAX_NAME_LENGTH) {
                errors["title"] = "название должно быть от 1 до $MAX_NAME_LENGTH символов"
            }
        }
        if (errors.isNotEmpty()) throw validationError(errors)

        request.cadence?.let { newCadence ->
            val clash = data().any {
                it.id != current.id &&
                        it.merchant_name.trim()
                            .equals(current.merchant_name.trim(), ignoreCase = true) &&
                        it.cadence == newCadence
            }
            if (clash) {
                throw ApiException(
                    ApiErrorCode.SUBSCRIPTION_EXISTS,
                    "Подписка с такой периодичностью уже есть"
                )
            }
        }

        val card = request.card_id?.let(::findCard)
        val today = clock.today()

        var updated = current.copy(
            title = request.title ?: current.title,
            cadence = request.cadence ?: current.cadence,
            next_expected_date = request.next_expected_date ?: current.next_expected_date,
            is_trial = request.is_trial ?: current.is_trial,
            explanation = request.explanation ?: current.explanation,
            card_id = card?.id ?: current.card_id,
            card_last4 = card?.last4 ?: current.card_last4
        )

        val newAmount = request.amount
        if (newAmount != null && newAmount != current.amount) {
            updated = updated.copy(amount = newAmount, previous_amount = current.amount)
            val corrected = HistoryItemDto(
                id = "h-c-${UUID.randomUUID()}",
                subscription_id = current.id,
                transaction_id = null,
                card_id = updated.card_id,
                amount = newAmount,
                currency = updated.currency,
                charged_at = today.toString(),
                source = HistorySourceDto.CORRECTED.value
            )
            val withoutSameDay = historyStore[current.id].orEmpty().filterNot {
                it.sourceType == HistorySourceDto.CORRECTED && it.charged_at == today.toString()
            }
            historyStore = historyStore + (current.id to (withoutSameDay + corrected))
        }

        store = data().map { if (it.id == current.id) updated else it }
        return updated.withStatus(today).toUi()
    }

    private fun findCard(id: String) =
        MockCards.all().firstOrNull { it.id == id }
            ?: throw ApiException(ApiErrorCode.CARD_NOT_FOUND, "Карта не найдена")

    private fun amountError(amount: Double): String? {
        val value = BigDecimal.valueOf(amount)
        return when {
            value.signum() <= 0 -> "сумма должна быть больше нуля"
            value.stripTrailingZeros().scale() > 2 -> "не больше двух знаков после запятой"
            else -> null
        }
    }

    private fun validationError(details: Map<String, String>) =
        ApiException(ApiErrorCode.VALIDATION_ERROR, "Ошибка валидации данных", details)

    fun removeSubscriptionsOfCard(cardId: String): Int {
        val removed = data().filter { it.card_id == cardId }.map { it.id }.toSet()
        if (removed.isEmpty()) return 0
        store = data().filterNot { it.id in removed }
        historyStore = historyStore - removed
        refundStore = refundStore - removed
        return removed.size
    }

    private fun data(): List<SubscriptionDto> = store ?: seed().also { store = it }

    private fun find(id: String): SubscriptionDto =
        data().firstOrNull { it.id == id }
            ?: throw ApiException(ApiErrorCode.SUBSCRIPTION_NOT_FOUND, "Подписка не найдена")

    private fun fail(operation: String) {
        failWith(operation)?.let { throw it }
    }

    private fun SubscriptionDto.moveFrom(
        vararg allowed: SubscriptionStateDto,
        transform: (SubscriptionDto) -> SubscriptionDto
    ): SubscriptionDto {
        if (stateType !in allowed) {
            throw ApiException(
                ApiErrorCode.INVALID_STATE_TRANSITION,
                "Это действие недоступно для подписки в текущем состоянии"
            )
        }
        return transform(this)
    }

    private fun SubscriptionDto.withStatus(today: LocalDate): SubscriptionDto {
        val next = next_expected_date.toLocalDate()
        val status = when {
            next.isBefore(today.minusDays(OVERDUE_GRACE_DAYS)) -> SubscriptionStatusDto.SKIPPED
            is_trial -> SubscriptionStatusDto.TRIAL
            !next.isAfter(today.plusDays(7)) -> SubscriptionStatusDto.UPCOMING
            else -> SubscriptionStatusDto.PAID
        }
        return copy(status = status.value)
    }

    private class Spec(
        val id: String,
        val name: String,
        val cadence: CadenceDto,
        val amount: Double,
        val confidence: Double,
        val card: String,
        val explanation: String,
        val daysSinceLast: Int,
        val charges: Int,
        val previous: Double? = null,
        val state: SubscriptionStateDto = SubscriptionStateDto.ACTIVE,
        val trial: Boolean = false,
        val missedFromEnd: Set<Int> = emptySet(),
        val nextInDays: Int? = null,
        val refundOfBack: Int? = null
    )

    private class Built(
        val subscription: SubscriptionDto,
        val history: List<HistoryItemDto>,
        val refunds: List<TransactionDto>
    )

    private fun specs(): List<Spec> = listOf(
        Spec(
            id = "1", name = "Подкасты Pro", cadence = CadenceDto.WEEKLY, amount = 100.0,
            confidence = 0.98, card = "9082",
            explanation = "Стабильный интервал 7 дней, сумма без изменений",
            daysSinceLast = 3, charges = 14, missedFromEnd = setOf(6)
        ),
        Spec(
            id = "2", name = "ИгроПасс", cadence = CadenceDto.MONTHLY, amount = 699.0,
            confidence = 0.84, card = "9082", trial = true,
            explanation = "Пробный период скоро заканчивается",
            daysSinceLast = 12, charges = 1, nextInDays = 2
        ),
        Spec(
            id = "3",
            name = "КиноМир",
            cadence = CadenceDto.MONTHLY,
            amount = 919.0,
            previous = 799.0,
            confidence = 0.86,
            card = "4417",
            explanation = "Интервал ~30 дней, цена выросла с 799 до 919 ₽",
            daysSinceLast = 10,
            charges = 6,
            missedFromEnd = setOf(1),
            refundOfBack = 2
        ),
        Spec(
            id = "4", name = "Учись онлайн", cadence = CadenceDto.YEARLY, amount = 1490.0,
            confidence = 0.9, card = "4417",
            explanation = "Ежегодный платёж, интервал 365 дней",
            daysSinceLast = 40, charges = 2
        ),
        Spec(
            id = "5", name = "Читалка", cadence = CadenceDto.MONTHLY, amount = 292.0,
            confidence = 0.4, card = "9082", state = SubscriptionStateDto.PENDING,
            explanation = "5 платежей за 5 месяцев, сумма почти не меняется",
            daysSinceLast = 3, charges = 5
        ),
        Spec(
            id = "6", name = "Музыка+", cadence = CadenceDto.MONTHLY, amount = 450.0,
            confidence = 0.97, card = "4417",
            explanation = "Стабильный интервал 30 дней, сумма без изменений",
            daysSinceLast = 27, charges = 8
        ),
        Spec(
            id = "7", name = "ОблакоБокс", cadence = CadenceDto.MONTHLY, amount = 750.0,
            confidence = 0.98, card = "4417",
            explanation = "6 платежей, интервал 30 дней, сумма без изменений",
            daysSinceLast = 12, charges = 6
        ),
        Spec(
            id = "8", name = "СпортКлуб", cadence = CadenceDto.MONTHLY, amount = 1200.0,
            confidence = 0.88, card = "9082",
            explanation = "Ежемесячные списания, последнее не найдено",
            daysSinceLast = 36, charges = 5
        ),
        Spec(
            id = "9", name = "Книжный клуб", cadence = CadenceDto.MONTHLY, amount = 349.0,
            confidence = 0.72, card = "4417", state = SubscriptionStateDto.PENDING,
            explanation = "4 платежа за 4 месяца, сумма не меняется",
            daysSinceLast = 8, charges = 4
        ),
        Spec(
            id = "10", name = "Подкасты+", cadence = CadenceDto.WEEKLY, amount = 99.0,
            confidence = 0.55, card = "9082", state = SubscriptionStateDto.PENDING,
            explanation = "6 списаний раз в 7 дней",
            daysSinceLast = 2, charges = 6
        )
    )

    private fun seed(): List<SubscriptionDto> {
        val today = clock.today()
        val subscriptions = mutableListOf<SubscriptionDto>()
        val history = mutableMapOf<String, List<HistoryItemDto>>()
        val refunds = mutableMapOf<String, List<TransactionDto>>()
        for (spec in specs()) {
            val built = build(spec, today)
            subscriptions += built.subscription
            history[spec.id] = built.history
            refunds[spec.id] = built.refunds
        }
        historyStore = history
        refundStore = refunds
        return subscriptions
    }

    private fun build(spec: Spec, today: LocalDate): Built {
        val last = alignAnchor(today.minusDays(spec.daysSinceLast.toLong()), spec.cadence)
        val dates = (0 until spec.charges)
            .filterNot { it in spec.missedFromEnd }
            .map { back -> last.plusCycles(spec.cadence, -back.toLong()) }
            .sorted()
        val firstSeen = dates.first()
        val lastSeen = dates.last()
        val next = spec.nextInDays?.let { today.plusDays(it.toLong()) }
            ?: lastSeen.plusCycles(spec.cadence, 1)
        val cardId = MockCards.idFor(spec.card)

        fun amountOn(date: LocalDate): Double =
            if (spec.previous != null && date != lastSeen) spec.previous else spec.amount

        val items = if (spec.trial) emptyList() else dates.mapIndexed { index, date ->
            HistoryItemDto(
                id = "h-${spec.id}-$index",
                subscription_id = spec.id,
                transaction_id = "t-${spec.id}-$index",
                card_id = cardId,
                amount = amountOn(date),
                currency = DEFAULT_CURRENCY,
                charged_at = date.toString(),
                source = HistorySourceDto.DETECTED.value
            )
        }

        val refunds = if (spec.trial) emptyList() else listOfNotNull(
            spec.refundOfBack?.let { back ->
                val chargeDate = last.plusCycles(spec.cadence, -back.toLong())
                val refundDate = chargeDate.plusDays(2)
                TransactionDto(
                    id = "t-refund-${spec.id}",
                    card_id = cardId.orEmpty(),
                    merchant_name = spec.name.uppercase(),
                    amount = amountOn(chargeDate),
                    currency = DEFAULT_CURRENCY,
                    transaction_date = refundDate.toString(),
                    transaction_type = TransactionTypeDto.CREDIT.value,
                    status = TransactionStatusDto.COMPLETED.value,
                    category = null,
                    is_synthetic = true,
                    created_at = "${refundDate}T09:00:00Z"
                )
            }
        )

        val subscription = SubscriptionDto(
            id = spec.id,
            user_id = USER_ID,
            merchant_name = spec.name,
            status = SubscriptionStatusDto.PAID.value,
            state = spec.state.value,
            amount = spec.amount,
            previous_amount = spec.previous,
            currency = DEFAULT_CURRENCY,
            cadence = spec.cadence.value,
            confidence_score = spec.confidence,
            next_expected_date = next.toString(),
            first_seen_date = firstSeen.toString(),
            last_seen_date = lastSeen.toString(),
            card_last4 = spec.card,
            card_id = cardId,
            is_trial = spec.trial,
            is_manual = false,
            explanation = spec.explanation
        )
        return Built(subscription, items, refunds)
    }

    private fun alignAnchor(date: LocalDate, cadence: CadenceDto): LocalDate =
        if (cadence != CadenceDto.WEEKLY && date.dayOfMonth > 28) date.withDayOfMonth(28) else date

    private fun LocalDate.plusCycles(cadence: CadenceDto, count: Long): LocalDate = when (cadence) {
        CadenceDto.WEEKLY -> plusWeeks(count)
        CadenceDto.MONTHLY -> plusMonths(count)
        CadenceDto.YEARLY -> plusYears(count)
        CadenceDto.UNKNOWN -> this
    }

    private companion object {
        const val USER_ID = "demo"
        const val OP_LIST = "subscriptions"
        const val OP_ONE = "subscription"
        const val OP_HISTORY = "history"
        const val OP_SUBSCRIPTION_HISTORY = "subscription_history"
        const val OP_TRANSACTIONS = "subscription_transactions"
        const val OP_CREATE = "create"
        const val OP_UPDATE = "update"
        const val MAX_NAME_LENGTH = 255
    }
}