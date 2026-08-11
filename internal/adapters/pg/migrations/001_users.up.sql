CREATE TABLE users (
    id          BIGSERIAL PRIMARY KEY,
    external_id TEXT UNIQUE NOT NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);
