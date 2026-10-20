-- +goose Up
-- +goose StatementBegin
-- cards ---------------------------------------------------------------
-- Полный номер карты не хранится: только последние 4 цифры.
CREATE TABLE cards (
    id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id        UUID         NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    card_number    VARCHAR(4)   NOT NULL
        CONSTRAINT chk_cards_number CHECK (card_number ~ '^[0-9]{4}$'),
    card_type      VARCHAR(20)  NOT NULL DEFAULT 'debit'
        CONSTRAINT chk_cards_type CHECK (card_type IN ('debit', 'credit', 'prepaid')),
    payment_system VARCHAR(20)  NOT NULL DEFAULT 'mir'
        CONSTRAINT chk_cards_payment_system CHECK (payment_system IN ('visa', 'mastercard', 'mir')),
    bank_name      VARCHAR(100) NOT NULL DEFAULT 'Т-Банк',
    card_name      VARCHAR(100) NULL,
    is_default     BOOLEAN      NOT NULL DEFAULT FALSE,
    is_active      BOOLEAN      NOT NULL DEFAULT TRUE,
    is_synthetic   BOOLEAN      NOT NULL DEFAULT FALSE,
    created_at     TIMESTAMPTZ  NOT NULL DEFAULT now(),
    updated_at     TIMESTAMPTZ  NOT NULL DEFAULT now()
);

CREATE INDEX idx_cards_user_active    ON cards (user_id, is_active);
CREATE INDEX idx_cards_user_default   ON cards (user_id, is_default);
CREATE INDEX idx_cards_user_synthetic ON cards (user_id, is_synthetic);

-- Не более одной карты по умолчанию на пользователя.
CREATE UNIQUE INDEX uq_cards_user_default ON cards (user_id) WHERE is_default;

-- transactions.card_id -------------------------------------------------
-- NOT NULL без DEFAULT: миграция рассчитана на пустую таблицу transactions
-- (на непустой она упадёт — историю нужно предварительно очистить).
-- NO ACTION (а не RESTRICT): карту с операциями удалить нельзя (только деактивировать),
-- но проверка выполняется в конце оператора, поэтому каскадное удаление пользователя
-- (users → cards и users → transactions) проходит корректно.
ALTER TABLE transactions
    ADD COLUMN card_id UUID NOT NULL REFERENCES cards(id) ON DELETE NO ACTION;

CREATE INDEX idx_transactions_card_date ON transactions (card_id, transaction_date);

-- subscriptions.card_id ------------------------------------------------
-- NULL допустим: подписка списывается с нескольких карт, основную определить не удалось.
ALTER TABLE subscriptions
    ADD COLUMN card_id UUID NULL REFERENCES cards(id) ON DELETE SET NULL;

CREATE INDEX idx_subscriptions_card ON subscriptions (card_id);

-- subscription_amount_history.card_id ----------------------------------
ALTER TABLE subscription_amount_history
    ADD COLUMN card_id UUID NULL REFERENCES cards(id) ON DELETE SET NULL;

CREATE INDEX idx_sah_card ON subscription_amount_history (card_id);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX IF EXISTS idx_sah_card;
ALTER TABLE subscription_amount_history DROP COLUMN card_id;

DROP INDEX IF EXISTS idx_subscriptions_card;
ALTER TABLE subscriptions DROP COLUMN card_id;

DROP INDEX IF EXISTS idx_transactions_card_date;
ALTER TABLE transactions DROP COLUMN card_id;

DROP TABLE IF EXISTS cards;
-- +goose StatementEnd
