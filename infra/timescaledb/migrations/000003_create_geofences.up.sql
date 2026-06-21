CREATE TABLE IF NOT EXISTS geofences (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL UNIQUE,
    min_latitude DOUBLE PRECISION NOT NULL,
    max_latitude DOUBLE PRECISION NOT NULL,
    min_longitude DOUBLE PRECISION NOT NULL,
    max_longitude DOUBLE PRECISION NOT NULL,
    critical BOOLEAN NOT NULL DEFAULT FALSE,
    active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT chk_geofence_latitudes
        CHECK (
            min_latitude BETWEEN -90 AND 90
            AND max_latitude BETWEEN -90 AND 90
            AND min_latitude <= max_latitude
        ),
    CONSTRAINT chk_geofence_longitudes
        CHECK (
            min_longitude BETWEEN -180 AND 180
            AND max_longitude BETWEEN -180 AND 180
            AND min_longitude <= max_longitude
        )
);

CREATE INDEX IF NOT EXISTS idx_geofences_active_critical
    ON geofences (active, critical);

INSERT INTO geofences (
    id,
    name,
    min_latitude,
    max_latitude,
    min_longitude,
    max_longitude,
    critical,
    active
)
VALUES
    ('bogota-centro', 'Bogota Centro', 4.58, 4.66, -74.12, -74.04, TRUE, TRUE),
    ('corredor-calle-80', 'Corredor Calle 80', 4.66, 4.74, -74.16, -74.04, TRUE, TRUE)
ON CONFLICT (id) DO UPDATE SET
    name = EXCLUDED.name,
    min_latitude = EXCLUDED.min_latitude,
    max_latitude = EXCLUDED.max_latitude,
    min_longitude = EXCLUDED.min_longitude,
    max_longitude = EXCLUDED.max_longitude,
    critical = EXCLUDED.critical,
    active = EXCLUDED.active,
    updated_at = now();
