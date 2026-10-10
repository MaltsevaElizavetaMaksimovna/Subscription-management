package com.example.mobile.subscriptions.data.mock

import com.example.mobile.subscriptions.domain.model.Cadence
import com.example.mobile.subscriptions.domain.model.SubscriptionDTO
import com.example.mobile.subscriptions.domain.model.SubscriptionStatus
import com.example.mobile.subscriptions.domain.repository.SubscriptionRepository
import java.time.LocalDate

class MockSubscriptionRepository : SubscriptionRepository {
    override suspend fun getSubscriptions(userId: String): List<SubscriptionDTO> {
        return listOf(
            SubscriptionDTO(
                id = "1",
                user_id = userId,
                merchant_name = "Подкасты Pro",
                status = SubscriptionStatus.UPCOMING,
                amount = 100.0,
                cadence = Cadence.MONTHLY,
                confidence_score = 0.98,
                next_expected_date = LocalDate.of(2026, 10, 7),
                first_seen_date = LocalDate.of(2024, 5, 7),
                last_seen_date = LocalDate.of(2026, 9, 7),
                explanation = "Prosto"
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
                explanation = "Prosto"
            ),
            SubscriptionDTO(
                id = "3",
                user_id = userId,
                merchant_name = "КиноМир",
                status = SubscriptionStatus.UPCOMING,
                amount = 919.0,
                cadence = Cadence.MONTHLY,
                confidence_score = 0.86,
                next_expected_date = LocalDate.of(2026, 10, 12),
                first_seen_date = LocalDate.of(2025, 11, 11),
                last_seen_date = LocalDate.of(2026, 9, 12),
                explanation = "Prosto"
            ),
            SubscriptionDTO(
                id = "4",
                user_id = userId,
                merchant_name = "ОблакоБокс",
                status = SubscriptionStatus.PAID,
                amount = 750.0,
                cadence = Cadence.MONTHLY,
                confidence_score = 0.98,
                next_expected_date = LocalDate.of(2026, 10, 3),
                first_seen_date = LocalDate.of(2026, 6, 3),
                last_seen_date = LocalDate.of(2026, 9, 3),
                explanation = "Prosto"
            )
        )
    }

    override suspend fun getSubscription(id: String): SubscriptionDTO {
        TODO("Not yet implemented")
    }
}