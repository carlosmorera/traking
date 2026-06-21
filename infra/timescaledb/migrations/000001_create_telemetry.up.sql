CREATE EXTENSION IF NOT EXISTS timescaledb;

CREATE TABLE IF NOT EXISTS vehicle_telemetry (
    occurred_at TIMESTAMPTZ NOT NULL,
    vehicle_id TEXT NOT NULL,
    driver_id TEXT,
    latitude DOUBLE PRECISION NOT NULL,
    longitude DOUBLE PRECISION NOT NULL,
    speed_kph DOUBLE PRECISION NOT NULL,
    heading_degrees DOUBLE PRECISION NOT NULL,
    ignition_on BOOLEAN NOT NULL,
    source TEXT NOT NULL,
    received_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    metadata JSONB NOT NULL DEFAULT '{}'::jsonb,
    PRIMARY KEY (vehicle_id, occurred_at)
);

SELECT create_hypertable(
    'vehicle_telemetry',
    by_range('occurred_at'),
    if_not_exists => TRUE,
    migrate_data => TRUE
);

SELECT add_dimension(
    'vehicle_telemetry',
    by_hash('vehicle_id', 8),
    if_not_exists => TRUE
);

CREATE INDEX IF NOT EXISTS idx_vehicle_telemetry_vehicle_time_desc
    ON vehicle_telemetry (vehicle_id, occurred_at DESC);

CREATE INDEX IF NOT EXISTS idx_vehicle_telemetry_received_at
    ON vehicle_telemetry (received_at DESC);

ALTER TABLE vehicle_telemetry
    SET (
        timescaledb.compress,
        timescaledb.compress_segmentby = 'vehicle_id',
        timescaledb.compress_orderby = 'occurred_at DESC'
    );

SELECT add_compression_policy('vehicle_telemetry', INTERVAL '7 days', if_not_exists => TRUE);

