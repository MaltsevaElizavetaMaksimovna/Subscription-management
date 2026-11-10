package com.example.mobile.subscriptions.data.remote.mapper

import com.example.mobile.subscriptions.data.remote.dto.TransactionDto
import com.example.mobile.subscriptions.data.remote.dto.TransactionStatusDto
import com.example.mobile.subscriptions.data.remote.dto.TransactionTypeDto
import com.example.mobile.subscriptions.data.remote.dto.statusType
import com.example.mobile.subscriptions.data.remote.dto.toLocalDate
import com.example.mobile.subscriptions.data.remote.dto.transactionType
import com.example.mobile.subscriptions.domain.model.Transaction
import com.example.mobile.subscriptions.domain.model.TransactionStatus
import com.example.mobile.subscriptions.domain.model.TransactionType

fun TransactionDto.toDomainOrNull(): Transaction? {
    val type = when (transactionType) {
        TransactionTypeDto.DEBIT -> TransactionType.DEBIT
        TransactionTypeDto.CREDIT -> TransactionType.CREDIT
        TransactionTypeDto.UNKNOWN -> return null
    }
    val txStatus = when (statusType) {
        TransactionStatusDto.COMPLETED -> TransactionStatus.COMPLETED
        TransactionStatusDto.FAILED -> TransactionStatus.FAILED
        TransactionStatusDto.UNKNOWN -> return null
    }
    return Transaction(
        id = id,
        cardId = card_id,
        merchantName = merchant_name,
        amount = amount,
        currency = currency,
        date = transaction_date.toLocalDate(),
        type = type,
        status = txStatus
    )
}