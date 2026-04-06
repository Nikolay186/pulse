CREATE TABLE IF NOT EXISTS events (
    id        String,
    source    String,
    type      String,
    timestamp DateTime,
    payload   String
) ENGINE = MergeTree()
ORDER BY (source, timestamp);
