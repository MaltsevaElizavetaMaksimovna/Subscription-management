-- +goose Up
-- +goose StatementBegin
-- users.disabled_at: отключённый пользователь не может войти и обновить сессию.
ALTER TABLE users ADD COLUMN disabled_at TIMESTAMPTZ NULL;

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
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS refresh_sessions;
ALTER TABLE users DROP COLUMN disabled_at;
-- +goose StatementEnd
