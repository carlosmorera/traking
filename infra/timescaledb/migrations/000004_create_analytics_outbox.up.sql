CREATE TABLE IF NOT EXISTS telemetry_analytics_outbox (
    event_id TEXT PRIMARY KEY,
    schema_version INTEGER NOT NULL,
    vehicle_id TEXT NOT NULL,
    driver_id TEXT,
    occurred_at TIMESTAMPTZ NOT NULL,
    speed_kph DOUBLE PRECISION NOT NULL,
    ignition_on BOOLEAN NOT NULL,
    source TEXT NOT NULL,
    distance_meters DOUBLE PRECISION NOT NULL,
    stopped_seconds DOUBLE PRECISION NOT NULL,
    attempts INTEGER NOT NULL DEFAULT 0,
    next_attempt_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    last_error TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    published_at TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_telemetry_analytics_outbox_pending
    ON telemetry_analytics_outbox (next_attempt_at, created_at)
    WHERE published_at IS NULL;
