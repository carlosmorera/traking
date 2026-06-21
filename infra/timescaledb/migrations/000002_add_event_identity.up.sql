SELECT remove_compression_policy('vehicle_telemetry', if_exists => TRUE);

SELECT decompress_chunk(chunk_name, true)
FROM show_chunks('vehicle_telemetry') AS chunk_name;

ALTER TABLE vehicle_telemetry
    SET (timescaledb.compress = false);

ALTER TABLE vehicle_telemetry
    ADD COLUMN IF NOT EXISTS event_id TEXT,
    ADD COLUMN IF NOT EXISTS schema_version INTEGER;

UPDATE vehicle_telemetry
SET
    event_id = COALESCE(
        event_id,
        'legacy-' || md5(vehicle_id || '|' || occurred_at::text)
    ),
    schema_version = COALESCE(schema_version, 1)
WHERE event_id IS NULL OR schema_version IS NULL;

ALTER TABLE vehicle_telemetry
    ALTER COLUMN event_id SET NOT NULL,
    ALTER COLUMN schema_version SET NOT NULL,
    ALTER COLUMN schema_version SET DEFAULT 1;

CREATE INDEX IF NOT EXISTS idx_vehicle_telemetry_event_id
    ON vehicle_telemetry (event_id);

CREATE TABLE IF NOT EXISTS telemetry_event_dedup (
    event_id TEXT PRIMARY KEY,
    occurred_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

INSERT INTO telemetry_event_dedup (event_id, occurred_at)
SELECT event_id, occurred_at
FROM vehicle_telemetry
ON CONFLICT (event_id) DO NOTHING;

CREATE INDEX IF NOT EXISTS idx_telemetry_event_dedup_created_at
    ON telemetry_event_dedup (created_at);

ALTER TABLE vehicle_telemetry
    SET (
        timescaledb.compress,
        timescaledb.compress_segmentby = 'vehicle_id',
        timescaledb.compress_orderby = 'occurred_at DESC'
    );

SELECT add_compression_policy('vehicle_telemetry', INTERVAL '7 days', if_not_exists => TRUE);
