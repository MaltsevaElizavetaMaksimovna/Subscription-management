package com.example.mobile.subscriptions.data.mock

import com.example.mobile.subscriptions.domain.model.Cadence
import com.example.mobile.subscriptions.domain.model.SubscriptionDTO
import com.example.mobile.subscriptions.domain.model.SubscriptionStatus
import com.example.mobile.subscriptions.domain.repository.SubscriptionRepository
import java.time.LocalDate

class MockSubscriptionRepository : SubscriptionRepository {

    private var subscriptions: List<SubscriptionDTO>? = null

    private fun data(userId: String = "demo"): List<SubscriptionDTO> =
        subscriptions ?: mockData(userId).also { subscriptions = it }

    override suspend fun getSubscriptions(userId: String): List<SubscriptionDTO> = data(userId)

    override suspend fun getSubscription(id: String): SubscriptionDTO =
        data().first { it.id == id }

    override suspend fun updateSubscriptionStatus(id: String, status: SubscriptionStatus) {
        subscriptions = data().map { if (it.id == id) it.copy(status = status) else it }
    }

    private fun mockData(userId: String): List<SubscriptionDTO> = listOf(
        SubscriptionDTO(
            id = "1",
            user_id = userId,
            merchant_name = "Подкасты Pro",
            status = SubscriptionStatus.UPCOMING,
            amount = 100.0,
            cadence = Cadence.WEEKLY,
            confidence_score = 0.98,
            next_expected_date = LocalDate.of(2026, 10, 7),
            first_seen_date = LocalDate.of(2024, 5, 7),
            last_seen_date = LocalDate.of(2026, 9, 30),
            card_last4 = "9082",
            explanation = "Стабильный интервал 7 дней, сумма без изменений"
        ),
        SubscriptionDTO(
            id = "2",
            user_id = userId,
            merchant_name = "ИгроПасс",
            status = SubscriptionStatus.TRIAL,
            amount = 699.0,
            cadence = Cadence.MONTHLY,
            confidence_score = 0.84,
            next_expected_date = LocalDate.of(2026, 10, 14),
            first_seen_date = LocalDate.of(2026, 9, 14),
            last_seen_date = LocalDate.of(2026, 9, 14),
            card_last4 = "9082",
            isTrial = true,
            explanation = "Пробный период заканчивается 14 октября"
        ),
        SubscriptionDTO(
            id = "3",
            user_id = userId,
            merchant_name = "КиноМир",
            status = SubscriptionStatus.UPCOMING,
            amount = 919.0,
            previous_amount = 799.0,
            cadence = Cadence.MONTHLY,
            confidence_score = 0.86,
            next_expected_date = LocalDate.of(2026, 10, 12),
            first_seen_date = LocalDate.of(2026, 5, 12),
            last_seen_date = LocalDate.of(2026, 9, 12),
            card_last4 = "4417",
            explanation = "Интервал ~30 дней, цена выросла с 799 до 919 ₽"
        ),
        SubscriptionDTO(
            id = "4",
            user_id = userId,
            merchant_name = "Учись онлайн",
            status = SubscriptionStatus.UPCOMING,
            amount = 1490.0,
            cadence = Cadence.ANNUAL,
            confidence_score = 0.9,
            next_expected_date = LocalDate.of(2026, 10, 20),
            first_seen_date = LocalDate.of(2025, 10, 20),
            last_seen_date = LocalDate.of(2025, 10, 20),
            card_last4 = "4417",
            explanation = "Ежегодный платёж, интервал 365 дней"
        ),
        SubscriptionDTO(
            id = "5",
            user_id = userId,
            merchant_name = "Читалка",
            status = SubscriptionStatus.SUGGESTED,
            amount = 292.0,
            cadence = Cadence.MONTHLY,
            confidence_score = 0.4,
            next_expected_date = LocalDate.of(2026, 10, 25),
            first_seen_date = LocalDate.of(2026, 5, 25),
            last_seen_date = LocalDate.of(2026, 9, 25),
            card_last4 = "9082",
            explanation = "5 платежей за 5 месяцев, сумма почти не меняется"
        ),
        SubscriptionDTO(
            id = "6",
            user_id = userId,
            merchant_name = "Музыка+",
            status = SubscriptionStatus.PAID,
            amount = 450.0,
            cadence = Cadence.MONTHLY,
            confidence_score = 0.97,
            next_expected_date = LocalDate.of(2026, 11, 1),
            first_seen_date = LocalDate.of(2025, 3, 1),
            last_seen_date = LocalDate.of(2026, 10, 1),
            card_last4 = "4417",
            explanation = "Стабильный интервал 30 дней, сумма без изменений"
        ),
        SubscriptionDTO(
            id = "7",
            user_id = userId,
            merchant_name = "ОблакоБокс",
            status = SubscriptionStatus.PAID,
            amount = 750.0,
            cadence = Cadence.MONTHLY,
            confidence_score = 0.98,
            next_expected_date = LocalDate.of(2026, 11, 3),
            first_seen_date = LocalDate.of(2026, 5, 3),
            last_seen_date = LocalDate.of(2026, 10, 3),
            card_last4 = "4417",
            explanation = "6 платежей, интервал 30 дней, сумма без изменений"
        )
    )
}