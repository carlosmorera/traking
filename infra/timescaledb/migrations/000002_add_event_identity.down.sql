SELECT remove_compression_policy('vehicle_telemetry', if_exists => TRUE);

SELECT decompress_chunk(chunk_name, true)
FROM show_chunks('vehicle_telemetry') AS chunk_name;

ALTER TABLE vehicle_telemetry
    SET (timescaledb.compress = false);

DROP TABLE IF EXISTS telemetry_event_dedup;

DROP INDEX IF EXISTS idx_vehicle_telemetry_event_id;

ALTER TABLE vehicle_telemetry
    DROP COLUMN IF EXISTS schema_version,
    DROP COLUMN IF EXISTS event_id;

ALTER TABLE vehicle_telemetry
    SET (
        timescaledb.compress,
        timescaledb.compress_segmentby = 'vehicle_id',
        timescaledb.compress_orderby = 'occurred_at DESC'
    );

SELECT add_compression_policy('vehicle_telemetry', INTERVAL '7 days', if_not_exists => TRUE);
