-- +goose Up
-- +goose StatementBegin
CREATE EXTENSION IF NOT EXISTS pgcrypto; -- gen_random_uuid() для PG < 13

-- users ---------------------------------------------------------------
CREATE TABLE users (
    id                UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    auth_type         VARCHAR(20)  NOT NULL
        CONSTRAINT chk_users_auth_type CHECK (auth_type IN ('guest', 'email', 'oauth')),
    email             VARCHAR(255) NULL,
    password_hash     VARCHAR(255) NULL,
    external_provider VARCHAR(20)  NULL,
    external_id       VARCHAR(255) NULL,
    display_name      VARCHAR(100) NULL,
    avatar_url        VARCHAR(500) NULL,
    avatar_updated_at TIMESTAMPTZ  NULL,
    created_at        TIMESTAMPTZ  NOT NULL DEFAULT now(),
    updated_at        TIMESTAMPTZ  NOT NULL DEFAULT now(),
    CONSTRAINT uq_users_email UNIQUE (email),
    CONSTRAINT uq_users_external UNIQUE (external_provider, external_id)
);

-- merchants -----------------------------------------------------------
CREATE TABLE merchants (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name       VARCHAR(255) NOT NULL,
    created_at TIMESTAMPTZ  NOT NULL DEFAULT now(),
    CONSTRAINT uq_merchants_name UNIQUE (name)
);

-- transactions --------------------------------------------------------
CREATE TABLE transactions (
    id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id          UUID          NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    merchant_id      UUID          NOT NULL REFERENCES merchants(id) ON DELETE RESTRICT,
    amount           NUMERIC(12,2) NOT NULL,
    currency         VARCHAR(3)    NOT NULL DEFAULT 'RUB',
    transaction_date DATE          NOT NULL,
    category         VARCHAR(50)   NULL,
    is_synthetic     BOOLEAN       NOT NULL DEFAULT FALSE,
    created_at       TIMESTAMPTZ   NOT NULL DEFAULT now()
);

CREATE INDEX idx_transactions_user_merchant_date
    ON transactions (user_id, merchant_id, transaction_date);
CREATE INDEX idx_transactions_user_date
    ON transactions (user_id, transaction_date);

-- subscriptions -------------------------------------------------------
CREATE TABLE subscriptions (
    id                 UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id            UUID          NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    merchant_id        UUID          NOT NULL REFERENCES merchants(id) ON DELETE RESTRICT,
    status             VARCHAR(20)   NOT NULL DEFAULT 'pending'
        CONSTRAINT chk_subscriptions_status CHECK (status IN ('active', 'hidden', 'rejected', 'pending')),
    confidence_score   NUMERIC(4,3)  NOT NULL
        CONSTRAINT chk_subscriptions_confidence CHECK (confidence_score BETWEEN 0 AND 1),
    cadence            VARCHAR(10)   NOT NULL
        CONSTRAINT chk_subscriptions_cadence CHECK (cadence IN ('weekly', 'monthly', 'yearly')),
    typical_amount     NUMERIC(12,2) NOT NULL,
    next_expected_date DATE          NOT NULL,
    first_seen_date    DATE          NOT NULL,
    last_seen_date     DATE          NOT NULL,
    explanation        JSONB         NOT NULL DEFAULT '{}'::jsonb,
    created_at         TIMESTAMPTZ   NOT NULL DEFAULT now(),
    updated_at         TIMESTAMPTZ   NOT NULL DEFAULT now(),
    -- идемпотентность пересчёта
    CONSTRAINT uq_subscriptions_user_merchant_cadence UNIQUE (user_id, merchant_id, cadence)
);

CREATE INDEX idx_subscriptions_user_status ON subscriptions (user_id, status);

-- subscription_amount_history -----------------------------------------
CREATE TABLE subscription_amount_history (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    subscription_id UUID          NOT NULL REFERENCES subscriptions(id) ON DELETE CASCADE,
    transaction_id  UUID          NULL REFERENCES transactions(id) ON DELETE SET NULL,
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
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS subscription_amount_history;
DROP TABLE IF EXISTS subscriptions;
DROP TABLE IF EXISTS transactions;
DROP TABLE IF EXISTS merchants;
DROP TABLE IF EXISTS users;
-- +goose StatementEnd
