package com.example.mobile.subscriptions.data.remote.dto

interface WireValue {
    val value: String
}

internal inline fun <reified T> wireEnum(
    value: String?,
    fallback: T
): T where T : Enum<T>, T : WireValue =
    enumValues<T>().firstOrNull { it.value == value } ?: fallback

enum class SubscriptionStateDto(override val value: String) : WireValue {
    ACTIVE("active"), HIDDEN("hidden"), REJECTED("rejected"), PENDING("pending"), UNKNOWN("");

    companion object {
        fun from(value: String?) = wireEnum(value, UNKNOWN)
    }
}

enum class SubscriptionStatusDto(override val value: String) : WireValue {
    PAID("paid"), UPCOMING("upcoming"), TRIAL("trial"), SKIPPED("skipped"), UNKNOWN("");

    companion object {
        fun from(value: String?) = wireEnum(value, UNKNOWN)
    }
}

enum class CadenceDto(override val value: String) : WireValue {
    WEEKLY("weekly"), MONTHLY("monthly"), YEARLY("yearly"), UNKNOWN("");

    companion object {
        fun from(value: String?) = wireEnum(value, UNKNOWN)
    }
}

enum class HistorySourceDto(override val value: String) : WireValue {
    DETECTED("detected"), MANUAL("manual"), CORRECTED("corrected"), UNKNOWN("");

    companion object {
        fun from(value: String?) = wireEnum(value, UNKNOWN)
    }
}

enum class CardTypeDto(override val value: String) : WireValue {
    DEBIT("debit"), CREDIT("credit"), PREPAID("prepaid"), UNKNOWN("");

    companion object {
        fun from(value: String?) = wireEnum(value, UNKNOWN)
    }
}

enum class PaymentSystemDto(override val value: String) : WireValue {
    VISA("visa"), MASTERCARD("mastercard"), MIR("mir"), UNKNOWN("");

    companion object {
        fun from(value: String?) = wireEnum(value, UNKNOWN)
    }
}

enum class TransactionTypeDto(override val value: String) : WireValue {
    DEBIT("DEBIT"), CREDIT("CREDIT"), UNKNOWN("");

    companion object {
        fun from(value: String?) = wireEnum(value, UNKNOWN)
    }
}

enum class TransactionStatusDto(override val value: String) : WireValue {
    COMPLETED("COMPLETED"), FAILED("FAILED"), UNKNOWN("");

    companion object {
        fun from(value: String?) = wireEnum(value, UNKNOWN)
    }
}

enum class HistoryKindDto(override val value: String) : WireValue {
    CHARGED("charged"), OVERDUE("overdue"), UNKNOWN("");

    companion object {
        fun from(value: String?) = wireEnum(value, UNKNOWN)
    }
}

enum class DetectionStatusDto(override val value: String) : WireValue {
    QUEUED("queued"), RUNNING("running"), DONE("done"), FAILED("failed"), UNKNOWN("");

    companion object {
        fun from(value: String?) = wireEnum(value, UNKNOWN)
    }
}