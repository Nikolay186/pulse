CREATE TABLE IF NOT EXISTS source_stats (
    source          TEXT           NOT NULL,
    window_start    TIMESTAMPTZ    NOT NULL,
    total_events    INT            NOT NULL DEFAULT 0,
    error_count     INT            NOT NULL DEFAULT 0,
    average_latency FLOAT,
    PRIMARY KEY (source, window_start)
);
