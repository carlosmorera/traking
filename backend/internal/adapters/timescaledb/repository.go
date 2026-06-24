package timescaledb

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/carlos/fleet-monitoring/backend/internal/domain"
	"github.com/carlos/fleet-monitoring/backend/internal/ports"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Config struct {
	Host     string
	Port     string
	Database string
	User     string
	Password string
	SSLMode  string
}

type TelemetryRepository struct {
	pool *pgxpool.Pool
}

func NewTelemetryRepository(ctx context.Context, config Config) (*TelemetryRepository, error) {
	dsn := fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s?sslmode=%s&pool_max_conns=20&pool_min_conns=2",
		config.User,
		config.Password,
		config.Host,
		config.Port,
		config.Database,
		config.SSLMode,
	)
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return nil, err
	}
	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := pool.Ping(pingCtx); err != nil {
		pool.Close()
		return nil, err
	}
	return &TelemetryRepository{pool: pool}, nil
}

func (repository *TelemetryRepository) Close() {
	repository.pool.Close()
}

func (repository *TelemetryRepository) Name() string {
	return "timescaledb"
}

func (repository *TelemetryRepository) Check(ctx context.Context) error {
	return repository.pool.Ping(ctx)
}

func (repository *TelemetryRepository) Save(ctx context.Context, point domain.TelemetryPoint) error {
	_, err := repository.SaveIfAbsent(ctx, point)
	return err
}

func (repository *TelemetryRepository) SaveIfAbsent(ctx context.Context, point domain.TelemetryPoint) (bool, error) {
	return repository.persist(ctx, point, nil)
}

func (repository *TelemetryRepository) PersistWithAnalytics(
	ctx context.Context,
	point domain.TelemetryPoint,
	analytics domain.TelemetryAnalyticsEvent,
) (bool, error) {
	return repository.persist(ctx, point, &analytics)
}

func (repository *TelemetryRepository) persist(
	ctx context.Context,
	point domain.TelemetryPoint,
	analytics *domain.TelemetryAnalyticsEvent,
) (bool, error) {
	metadata, err := json.Marshal(point.Metadata)
	if err != nil {
		return false, err
	}

	transaction, err := repository.pool.Begin(ctx)
	if err != nil {
		return false, err
	}
	defer transaction.Rollback(ctx)

	commandTag, err := transaction.Exec(ctx, `
		INSERT INTO telemetry_event_dedup (event_id, occurred_at)
		VALUES ($1, $2)
		ON CONFLICT (event_id) DO NOTHING
	`, point.EventID, point.OccurredAt)
	if err != nil {
		return false, err
	}
	if commandTag.RowsAffected() == 0 {
		return false, nil
	}

	telemetryTag, err := transaction.Exec(ctx, `
		INSERT INTO vehicle_telemetry (
			event_id,
			schema_version,
			occurred_at,
			vehicle_id,
			driver_id,
			latitude,
			longitude,
			speed_kph,
			heading_degrees,
			ignition_on,
			source,
			received_at,
			metadata
		)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13)
		ON CONFLICT (vehicle_id, occurred_at) DO NOTHING
	`, point.EventID, point.SchemaVersion, point.OccurredAt, point.VehicleID, nullable(point.DriverID), point.Latitude, point.Longitude, point.SpeedKPH, point.HeadingDegrees, point.IgnitionOn, point.Source, point.ReceivedAt, metadata)
	if err != nil {
		return false, err
	}
	if telemetryTag.RowsAffected() == 0 {
		return false, domain.ErrTelemetryIdentityConflict
	}

	if analytics != nil {
		_, err = transaction.Exec(ctx, `
			INSERT INTO telemetry_analytics_outbox (
				event_id,
				schema_version,
				vehicle_id,
				driver_id,
				occurred_at,
				speed_kph,
				ignition_on,
				source,
				distance_meters,
				stopped_seconds
			)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)
		`, analytics.EventID, analytics.SchemaVersion, analytics.VehicleID,
			nullable(analytics.DriverID), analytics.OccurredAt, analytics.SpeedKPH,
			analytics.IgnitionOn, analytics.Source, analytics.DistanceMeters,
			analytics.StoppedSeconds)
		if err != nil {
			return false, err
		}
	}

	if err := transaction.Commit(ctx); err != nil {
		return false, err
	}
	return true, nil
}

func (repository *TelemetryRepository) PendingAnalytics(
	ctx context.Context,
	limit int,
) ([]domain.TelemetryAnalyticsEvent, error) {
	rows, err := repository.pool.Query(ctx, `
		SELECT
			event_id,
			schema_version,
			vehicle_id,
			COALESCE(driver_id, ''),
			occurred_at,
			speed_kph,
			ignition_on,
			source,
			distance_meters,
			stopped_seconds
		FROM telemetry_analytics_outbox
		WHERE published_at IS NULL
		  AND next_attempt_at <= now()
		ORDER BY created_at
		LIMIT $1
	`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	events := make([]domain.TelemetryAnalyticsEvent, 0, limit)
	for rows.Next() {
		var event domain.TelemetryAnalyticsEvent
		if err := rows.Scan(
			&event.EventID,
			&event.SchemaVersion,
			&event.VehicleID,
			&event.DriverID,
			&event.OccurredAt,
			&event.SpeedKPH,
			&event.IgnitionOn,
			&event.Source,
			&event.DistanceMeters,
			&event.StoppedSeconds,
		); err != nil {
			return nil, err
		}
		events = append(events, event)
	}
	return events, rows.Err()
}

func (repository *TelemetryRepository) MarkAnalyticsPublished(ctx context.Context, eventID string) error {
	_, err := repository.pool.Exec(ctx, `
		UPDATE telemetry_analytics_outbox
		SET published_at = now(), last_error = NULL
		WHERE event_id = $1
	`, eventID)
	return err
}

func (repository *TelemetryRepository) RecordAnalyticsFailure(
	ctx context.Context,
	eventID string,
	cause string,
	retryAt time.Time,
) error {
	_, err := repository.pool.Exec(ctx, `
		UPDATE telemetry_analytics_outbox
		SET attempts = attempts + 1,
		    last_error = $2,
		    next_attempt_at = $3
		WHERE event_id = $1
		  AND published_at IS NULL
	`, eventID, cause, retryAt)
	return err
}

func (repository *TelemetryRepository) LatestByVehicle(ctx context.Context, vehicleID string) (domain.TelemetryPoint, error) {
	return repository.telemetryPoint(ctx, `
		WHERE vehicle_id = $1
		ORDER BY occurred_at DESC
		LIMIT 1
	`, vehicleID)
}

func (repository *TelemetryRepository) PreviousByVehicle(ctx context.Context, vehicleID string, before time.Time) (domain.TelemetryPoint, error) {
	return repository.telemetryPoint(ctx, `
		WHERE vehicle_id = $1 AND occurred_at < $2
		ORDER BY occurred_at DESC
		LIMIT 1
	`, vehicleID, before)
}

func (repository *TelemetryRepository) LatestFleet(ctx context.Context, limit int) ([]domain.TelemetryPoint, error) {
	rows, err := repository.pool.Query(ctx, `
		WITH latest AS (
			SELECT DISTINCT ON (vehicle_id)
				event_id,
				schema_version,
				vehicle_id,
				COALESCE(driver_id, '') AS driver_id,
				occurred_at,
				latitude,
				longitude,
				speed_kph,
				heading_degrees,
				ignition_on,
				source,
				received_at,
				metadata
			FROM vehicle_telemetry
			ORDER BY vehicle_id, occurred_at DESC
		)
		SELECT
			event_id,
			schema_version,
			vehicle_id,
			driver_id,
			occurred_at,
			latitude,
			longitude,
			speed_kph,
			heading_degrees,
			ignition_on,
			source,
			received_at,
			metadata
		FROM latest
		ORDER BY occurred_at DESC
		LIMIT $1
	`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	points := make([]domain.TelemetryPoint, 0)
	for rows.Next() {
		var point domain.TelemetryPoint
		var metadata []byte
		if err := rows.Scan(
			&point.EventID,
			&point.SchemaVersion,
			&point.VehicleID,
			&point.DriverID,
			&point.OccurredAt,
			&point.Latitude,
			&point.Longitude,
			&point.SpeedKPH,
			&point.HeadingDegrees,
			&point.IgnitionOn,
			&point.Source,
			&point.ReceivedAt,
			&metadata,
		); err != nil {
			return nil, err
		}
		if len(metadata) > 0 {
			if err := json.Unmarshal(metadata, &point.Metadata); err != nil {
				return nil, err
			}
		}
		points = append(points, point)
	}
	return points, rows.Err()
}

func (repository *TelemetryRepository) telemetryPoint(ctx context.Context, suffix string, arguments ...any) (domain.TelemetryPoint, error) {
	var point domain.TelemetryPoint
	var metadata []byte
	query := `
		SELECT
			event_id,
			schema_version,
			vehicle_id,
			COALESCE(driver_id, ''),
			occurred_at,
			latitude,
			longitude,
			speed_kph,
			heading_degrees,
			ignition_on,
			source,
			received_at,
			metadata
		FROM vehicle_telemetry
	` + suffix
	err := repository.pool.QueryRow(ctx, query, arguments...).Scan(
		&point.EventID,
		&point.SchemaVersion,
		&point.VehicleID,
		&point.DriverID,
		&point.OccurredAt,
		&point.Latitude,
		&point.Longitude,
		&point.SpeedKPH,
		&point.HeadingDegrees,
		&point.IgnitionOn,
		&point.Source,
		&point.ReceivedAt,
		&metadata,
	)
	if err == pgx.ErrNoRows {
		return domain.TelemetryPoint{}, domain.ErrTelemetryNotFound
	}
	if err != nil {
		return domain.TelemetryPoint{}, err
	}
	if len(metadata) > 0 {
		if err := json.Unmarshal(metadata, &point.Metadata); err != nil {
			return domain.TelemetryPoint{}, err
		}
	}
	return point, nil
}

func nullable(value string) any {
	if value == "" {
		return nil
	}
	return value
}

func (repository *TelemetryRepository) ListActive(ctx context.Context, criticalOnly bool) ([]domain.Geofence, error) {
	rows, err := repository.pool.Query(ctx, `
		SELECT
			id,
			name,
			min_latitude,
			max_latitude,
			min_longitude,
			max_longitude,
			critical,
			active
		FROM geofences
		WHERE active = TRUE
		  AND ($1 = FALSE OR critical = TRUE)
		ORDER BY name
	`, criticalOnly)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	geofences := make([]domain.Geofence, 0)
	for rows.Next() {
		var geofence domain.Geofence
		if err := rows.Scan(
			&geofence.ID,
			&geofence.Name,
			&geofence.MinLatitude,
			&geofence.MaxLatitude,
			&geofence.MinLongitude,
			&geofence.MaxLongitude,
			&geofence.Critical,
			&geofence.Active,
		); err != nil {
			return nil, err
		}
		geofences = append(geofences, geofence)
	}
	return geofences, rows.Err()
}

func (repository *TelemetryRepository) StoppedVehicles(ctx context.Context, minimumStopped time.Duration) ([]ports.StoppedVehicle, error) {
	rows, err := repository.pool.Query(ctx, `
		WITH latest AS (
			SELECT DISTINCT ON (vehicle_id)
				vehicle_id,
				COALESCE(driver_id, '') AS driver_id,
				occurred_at,
				latitude,
				longitude,
				speed_kph
			FROM vehicle_telemetry
			ORDER BY vehicle_id, occurred_at DESC
		), last_movement AS (
			SELECT vehicle_id, MAX(occurred_at) AS last_movement_at
			FROM vehicle_telemetry
			WHERE speed_kph > 1
			GROUP BY vehicle_id
		)
		SELECT
			latest.vehicle_id,
			latest.driver_id,
			latest.latitude,
			latest.longitude,
			EXTRACT(EPOCH FROM (now() - COALESCE(last_movement.last_movement_at, latest.occurred_at))) / 60.0 AS stopped_minutes,
			COALESCE(last_movement.last_movement_at, latest.occurred_at) AS last_movement_at,
			latest.occurred_at AS last_seen_at
		FROM latest
		LEFT JOIN last_movement ON last_movement.vehicle_id = latest.vehicle_id
		WHERE latest.speed_kph <= 1
		  AND now() - COALESCE(last_movement.last_movement_at, latest.occurred_at) >= $1::interval
		ORDER BY stopped_minutes DESC
		LIMIT 100
	`, minimumStopped.String())
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	vehicles := make([]ports.StoppedVehicle, 0)
	for rows.Next() {
		var vehicle ports.StoppedVehicle
		if err := rows.Scan(
			&vehicle.VehicleID,
			&vehicle.DriverID,
			&vehicle.Latitude,
			&vehicle.Longitude,
			&vehicle.StoppedMinutes,
			&vehicle.LastMovementAt,
			&vehicle.LastSeenAt,
		); err != nil {
			return nil, err
		}
		vehicles = append(vehicles, vehicle)
	}
	return vehicles, rows.Err()
}

func (repository *TelemetryRepository) FleetAnalyticsSummary(ctx context.Context, limit int) ([]ports.FleetAnalyticsSummary, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	rows, err := repository.pool.Query(ctx, `
		SELECT
			vehicle_id,
			COUNT(*) AS events,
			COALESCE(SUM(distance_meters), 0) AS distance_meters,
			COALESCE(SUM(stopped_seconds), 0) AS stopped_seconds,
			COALESCE(MAX(speed_kph), 0) AS max_speed_kph
		FROM telemetry_analytics_outbox
		GROUP BY vehicle_id
		ORDER BY events DESC, vehicle_id ASC
		LIMIT $1
	`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	summaries := make([]ports.FleetAnalyticsSummary, 0)
	for rows.Next() {
		var summary ports.FleetAnalyticsSummary
		if err := rows.Scan(
			&summary.VehicleID,
			&summary.Events,
			&summary.DistanceMeters,
			&summary.StoppedSeconds,
			&summary.MaxSpeedKPH,
		); err != nil {
			return nil, err
		}
		summaries = append(summaries, summary)
	}
	return summaries, rows.Err()
}

func (repository *TelemetryRepository) SpeedingVehicles(
	ctx context.Context,
	minimumSpeedKPH float64,
	limit int,
) ([]ports.SpeedingVehicle, error) {
	if minimumSpeedKPH <= 0 {
		minimumSpeedKPH = 30
	}
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	rows, err := repository.pool.Query(ctx, `
		SELECT DISTINCT ON (vehicle_id)
			vehicle_id,
			COALESCE(driver_id, '') AS driver_id,
			latitude,
			longitude,
			speed_kph,
			occurred_at,
			event_id
		FROM vehicle_telemetry
		WHERE speed_kph > $1
		ORDER BY vehicle_id, occurred_at DESC
		LIMIT $2
	`, minimumSpeedKPH, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	vehicles := make([]ports.SpeedingVehicle, 0)
	for rows.Next() {
		var vehicle ports.SpeedingVehicle
		if err := rows.Scan(
			&vehicle.VehicleID,
			&vehicle.DriverID,
			&vehicle.Latitude,
			&vehicle.Longitude,
			&vehicle.SpeedKPH,
			&vehicle.OccurredAt,
			&vehicle.EventID,
		); err != nil {
			return nil, err
		}
		vehicles = append(vehicles, vehicle)
	}
	return vehicles, rows.Err()
}

func (repository *TelemetryRepository) LowSpeedVehicles(
	ctx context.Context,
	maxSpeedKPH float64,
	limit int,
) ([]ports.SpeedingVehicle, error) {
	if maxSpeedKPH <= 0 || maxSpeedKPH > 300 {
		maxSpeedKPH = 10
	}
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	rows, err := repository.pool.Query(ctx, `
		WITH latest AS (
			SELECT DISTINCT ON (vehicle_id)
				vehicle_id,
				COALESCE(driver_id, '') AS driver_id,
				latitude,
				longitude,
				speed_kph,
				occurred_at,
				event_id
			FROM vehicle_telemetry
			ORDER BY vehicle_id, occurred_at DESC
		)
		SELECT
			vehicle_id,
			driver_id,
			latitude,
			longitude,
			speed_kph,
			occurred_at,
			event_id
		FROM latest
		WHERE speed_kph > 0 AND speed_kph < $1
		ORDER BY speed_kph ASC, occurred_at DESC
		LIMIT $2
	`, maxSpeedKPH, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	vehicles := make([]ports.SpeedingVehicle, 0)
	for rows.Next() {
		var vehicle ports.SpeedingVehicle
		if err := rows.Scan(
			&vehicle.VehicleID,
			&vehicle.DriverID,
			&vehicle.Latitude,
			&vehicle.Longitude,
			&vehicle.SpeedKPH,
			&vehicle.OccurredAt,
			&vehicle.EventID,
		); err != nil {
			return nil, err
		}
		vehicles = append(vehicles, vehicle)
	}
	return vehicles, rows.Err()
}
