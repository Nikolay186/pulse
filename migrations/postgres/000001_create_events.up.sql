CREATE TABLE IF NOT EXISTS events (
    id          TEXT        NOT NULL PRIMARY KEY,
    source      TEXT        NOT NULL,
    type        TEXT        NOT NULL,
    timestamp   TIMESTAMPTZ NOT NULL,
    payload     JSONB
);
