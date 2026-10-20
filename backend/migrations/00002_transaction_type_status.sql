-- +goose Up
-- +goose StatementBegin
-- Направление и статус операции. Сумма (amount) всегда положительная;
-- возврат — это отдельная CREDIT-операция без обязательной ссылки на исходную.
ALTER TABLE transactions
    ADD COLUMN transaction_type VARCHAR(10) NOT NULL DEFAULT 'DEBIT'
        CONSTRAINT chk_transactions_type CHECK (transaction_type IN ('DEBIT', 'CREDIT')),
    ADD COLUMN status VARCHAR(10) NOT NULL DEFAULT 'COMPLETED'
        CONSTRAINT chk_transactions_status CHECK (status IN ('COMPLETED', 'FAILED')),
    ADD CONSTRAINT chk_transactions_amount_positive CHECK (amount > 0);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE transactions
    DROP CONSTRAINT chk_transactions_amount_positive,
    DROP COLUMN status,
    DROP COLUMN transaction_type;
-- +goose StatementEnd
