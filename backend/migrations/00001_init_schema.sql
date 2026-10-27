-- +goose Up
-- +goose StatementBegin
CREATE EXTENSION IF NOT EXISTS pgcrypto; -- gen_random_uuid() для PG < 13

-- users ---------------------------------------------------------------
-- Единственный способ входа - email + пароль (гостей и OAuth нет).
-- disabled_at: отключённый пользователь не может войти и обновить сессию.
CREATE TABLE users (
    id                UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email             VARCHAR(255) NOT NULL,
    password_hash     VARCHAR(255) NOT NULL,
    display_name      VARCHAR(100) NULL,
    avatar_url        VARCHAR(500) NULL,
    avatar_updated_at TIMESTAMPTZ  NULL,
    disabled_at       TIMESTAMPTZ  NULL,
    created_at        TIMESTAMPTZ  NOT NULL DEFAULT now(),
    updated_at        TIMESTAMPTZ  NOT NULL DEFAULT now(),
    CONSTRAINT uq_users_email UNIQUE (email)
);

-- refresh_sessions ----------------------------------------------------
-- Refresh-токены. Одна строка = один выданный токен; цепочка ротации = family (family_id = sid в access JWT).
-- Хранится только SHA-256 токена. Время задаётся приложением (инъектируемые часы), без DEFAULT now().
CREATE TABLE refresh_sessions (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    family_id           UUID         NOT NULL,
    user_id             UUID         NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    token_hash          BYTEA        NOT NULL
        CONSTRAINT chk_refresh_token_hash_len CHECK (octet_length(token_hash) = 32),
    parent_id           UUID         NULL REFERENCES refresh_sessions(id) ON DELETE SET NULL,
    user_agent          VARCHAR(512) NOT NULL DEFAULT '',
    ip                  VARCHAR(45)  NOT NULL DEFAULT '',
    family_created_at   TIMESTAMPTZ  NOT NULL, -- начало цепочки (для списка сессий)
    created_at          TIMESTAMPTZ  NOT NULL, -- выдача этого токена (= последнее использование семьи)
    used_at             TIMESTAMPTZ  NULL,     -- токен обменян на новый
    expires_at          TIMESTAMPTZ  NOT NULL, -- скользящий срок
    absolute_expires_at TIMESTAMPTZ  NOT NULL, -- абсолютный предел жизни цепочки
    revoked_at          TIMESTAMPTZ  NULL,
    revoke_reason       VARCHAR(30)  NULL,
    CONSTRAINT uq_refresh_token_hash UNIQUE (token_hash)
);

CREATE INDEX idx_refresh_family  ON refresh_sessions (family_id);
CREATE INDEX idx_refresh_expires ON refresh_sessions (expires_at);
-- «Голова» живой цепочки: ровно одна такая строка на активную семью.
CREATE INDEX idx_refresh_active_heads ON refresh_sessions (user_id)
    WHERE used_at IS NULL AND revoked_at IS NULL;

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

-- merchants -----------------------------------------------------------
CREATE TABLE merchants (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name       VARCHAR(255) NOT NULL,
    icon_url   VARCHAR(500) NULL,
    created_at TIMESTAMPTZ  NOT NULL DEFAULT now(),
    CONSTRAINT uq_merchants_name UNIQUE (name)
);

-- transactions --------------------------------------------------------
-- Направление и статус операции. Сумма (amount) всегда положительная;
-- возврат - это отдельная CREDIT-операция без обязательной ссылки на исходную.
-- NO ACTION у card_id (а не RESTRICT): карту с операциями удалить нельзя (только деактивировать),
-- но проверка выполняется в конце оператора, поэтому каскадное удаление пользователя
-- (users -> cards и users -> transactions) проходит корректно.
CREATE TABLE transactions (
    id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id          UUID          NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    card_id          UUID          NOT NULL REFERENCES cards(id) ON DELETE NO ACTION,
    merchant_id      UUID          NOT NULL REFERENCES merchants(id) ON DELETE RESTRICT,
    amount           NUMERIC(12,2) NOT NULL
        CONSTRAINT chk_transactions_amount_positive CHECK (amount > 0),
    currency         VARCHAR(3)    NOT NULL DEFAULT 'RUB',
    transaction_date DATE          NOT NULL,
    category         VARCHAR(50)   NULL,
    is_synthetic     BOOLEAN       NOT NULL DEFAULT FALSE,
    transaction_type VARCHAR(10)   NOT NULL DEFAULT 'DEBIT'
        CONSTRAINT chk_transactions_type CHECK (transaction_type IN ('DEBIT', 'CREDIT')),
    status           VARCHAR(10)   NOT NULL DEFAULT 'COMPLETED'
        CONSTRAINT chk_transactions_status CHECK (status IN ('COMPLETED', 'FAILED')),
    created_at       TIMESTAMPTZ   NOT NULL DEFAULT now()
);

CREATE INDEX idx_transactions_user_merchant_date
    ON transactions (user_id, merchant_id, transaction_date);
CREATE INDEX idx_transactions_user_date
    ON transactions (user_id, transaction_date);
CREATE INDEX idx_transactions_card_date
    ON transactions (card_id, transaction_date);

-- subscriptions -------------------------------------------------------
-- state - решение пользователя (хранится): active | hidden | rejected | pending.
-- Отображаемый статус для мобильного клиента (paid | upcoming | trial | skipped)
-- в БД не хранится: он вычисляется на сервере при формировании ответа.
-- is_manual - подписка добавлена пользователем вручную (а не найдена детектором).
-- is_trial, previous_amount, explanation, card_last4 задаёт пользователь (или детектор).
-- card_id NULL допустим: подписка списывается с нескольких карт либо карта не заведена;
-- card_last4 хранится отдельно и не зависит от наличия карты в таблице cards.
CREATE TABLE subscriptions (
    id                 UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id            UUID          NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    merchant_id        UUID          NOT NULL REFERENCES merchants(id) ON DELETE RESTRICT,
    card_id            UUID          NULL REFERENCES cards(id) ON DELETE SET NULL,
    state              VARCHAR(20)   NOT NULL DEFAULT 'pending'
        CONSTRAINT chk_subscriptions_state CHECK (state IN ('active', 'hidden', 'rejected', 'pending')),
    is_manual          BOOLEAN       NOT NULL DEFAULT FALSE,
    is_trial           BOOLEAN       NOT NULL DEFAULT FALSE,
    confidence_score   NUMERIC(4,3)  NOT NULL
        CONSTRAINT chk_subscriptions_confidence CHECK (confidence_score BETWEEN 0 AND 1),
    cadence            VARCHAR(10)   NOT NULL
        CONSTRAINT chk_subscriptions_cadence CHECK (cadence IN ('weekly', 'monthly', 'yearly')),
    typical_amount     NUMERIC(12,2) NOT NULL
        CONSTRAINT chk_subscriptions_amount_positive CHECK (typical_amount > 0),
    previous_amount    NUMERIC(12,2) NULL
        CONSTRAINT chk_subscriptions_prev_amount_positive CHECK (previous_amount > 0),
    currency           VARCHAR(3)    NOT NULL DEFAULT 'RUB',
    card_last4         VARCHAR(4)    NULL
        CONSTRAINT chk_subscriptions_card_last4 CHECK (card_last4 ~ '^[0-9]{4}$'),
    next_expected_date DATE          NOT NULL,
    first_seen_date    DATE          NOT NULL,
    last_seen_date     DATE          NOT NULL,
    explanation        TEXT          NOT NULL DEFAULT '',
    created_at         TIMESTAMPTZ   NOT NULL DEFAULT now(),
    updated_at         TIMESTAMPTZ   NOT NULL DEFAULT now(),
    -- идемпотентность пересчёта
    CONSTRAINT uq_subscriptions_user_merchant_cadence UNIQUE (user_id, merchant_id, cadence)
);

CREATE INDEX idx_subscriptions_user_state ON subscriptions (user_id, state);
CREATE INDEX idx_subscriptions_card ON subscriptions (card_id);

-- subscription_amount_history -----------------------------------------
-- История списаний подписки. transaction_id NULL - ручная запись.
CREATE TABLE subscription_amount_history (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    subscription_id UUID          NOT NULL REFERENCES subscriptions(id) ON DELETE CASCADE,
    transaction_id  UUID          NULL REFERENCES transactions(id) ON DELETE SET NULL,
    card_id         UUID          NULL REFERENCES cards(id) ON DELETE SET NULL,
    amount          NUMERIC(12,2) NOT NULL,
    currency        VARCHAR(3)    NOT NULL DEFAULT 'RUB',
    charged_at      DATE          NOT NULL,
    source          VARCHAR(20)   NOT NULL DEFAULT 'detected'
        CONSTRAINT chk_sah_source CHECK (source IN ('detected', 'manual', 'corrected')),
    created_at      TIMESTAMPTZ   NOT NULL DEFAULT now(),
    CONSTRAINT uq_sah_subscription_transaction UNIQUE (subscription_id, transaction_id)
);

-- UNIQUE не считает NULL равными, поэтому для ручных записей (transaction_id IS NULL)
-- идемпотентность обеспечивает частичный индекс.
CREATE UNIQUE INDEX uq_sah_manual_per_day
    ON subscription_amount_history (subscription_id, charged_at)
    WHERE transaction_id IS NULL;

CREATE INDEX idx_sah_subscription_charged
    ON subscription_amount_history (subscription_id, charged_at);
CREATE INDEX idx_sah_subscription_charged_desc
    ON subscription_amount_history (subscription_id, charged_at DESC);
CREATE INDEX idx_sah_transaction
    ON subscription_amount_history (transaction_id);
CREATE INDEX idx_sah_card ON subscription_amount_history (card_id);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS subscription_amount_history;
DROP TABLE IF EXISTS subscriptions;
DROP TABLE IF EXISTS transactions;
DROP TABLE IF EXISTS merchants;
DROP TABLE IF EXISTS cards;
DROP TABLE IF EXISTS refresh_sessions;
DROP TABLE IF EXISTS users;
-- +goose StatementEnd
