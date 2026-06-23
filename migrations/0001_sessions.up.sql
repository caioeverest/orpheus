CREATE TABLE sessions (
    id              bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    host_token_hash text,
    session_token   text UNIQUE,
    started_at      timestamptz NOT NULL DEFAULT now(),
    ended_at        timestamptz
);

CREATE INDEX idx_sessions_active ON sessions (id DESC) WHERE ended_at IS NULL;
CREATE INDEX idx_sessions_cursor ON sessions (started_at DESC, id DESC);
