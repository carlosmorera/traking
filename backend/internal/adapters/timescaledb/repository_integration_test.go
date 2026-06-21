//go:build integration

package timescaledb

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/carlos/fleet-monitoring/backend/internal/domain"
)

func TestRepositorySaveIfAbsentAndLatest(t *testing.T) {
	port := os.Getenv("INTEGRATION_POSTGRES_PORT")
	if port == "" {
		port = "55432"
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	repository, err := NewTelemetryRepository(ctx, Config{
		Host:     "localhost",
		Port:     port,
		Database: "fleet_monitoring_test",
		User:     "fleet",
		Password: "fleet",
		SSLMode:  "disable",
	})
	if err != nil {
		t.Fatalf("connect repository: %v", err)
	}
	defer repository.Close()

	suffix := time.Now().UTC().UnixNano()
	point := domain.TelemetryPoint{
		EventID:        fmt.Sprintf("evt-integration-%d", suffix),
		SchemaVersion:  domain.CurrentTelemetrySchemaVersion,
		VehicleID:      fmt.Sprintf("veh-integration-%d", suffix),
		OccurredAt:     time.Now().UTC(),
		Latitude:       4.62,
		Longitude:      -74.08,
		SpeedKPH:       15,
		HeadingDegrees: 90,
		IgnitionOn:     true,
		Source:         "integration-test",
		ReceivedAt:     time.Now().UTC(),
		Metadata:       map[string]string{"suite": "repository"},
	}
	t.Cleanup(func() {
		cleanupCtx, cleanupCancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cleanupCancel()
		_, _ = repository.pool.Exec(cleanupCtx, "DELETE FROM telemetry_analytics_outbox WHERE event_id = $1", point.EventID)
		_, _ = repository.pool.Exec(cleanupCtx, "DELETE FROM vehicle_telemetry WHERE event_id = $1", point.EventID)
		_, _ = repository.pool.Exec(cleanupCtx, "DELETE FROM telemetry_event_dedup WHERE event_id = $1", point.EventID)
	})

	analytics := domain.BuildTelemetryAnalytics(point, nil)
	inserted, err := repository.PersistWithAnalytics(ctx, point, analytics)
	if err != nil || !inserted {
		t.Fatalf("first PersistWithAnalytics inserted=%v err=%v", inserted, err)
	}
	inserted, err = repository.PersistWithAnalytics(ctx, point, analytics)
	if err != nil || inserted {
		t.Fatalf("duplicate PersistWithAnalytics inserted=%v err=%v", inserted, err)
	}

	pending, err := repository.PendingAnalytics(ctx, 10)
	if err != nil || len(pending) != 1 || pending[0].EventID != point.EventID {
		t.Fatalf("expected durable analytics event, pending=%#v err=%v", pending, err)
	}
	if err := repository.MarkAnalyticsPublished(ctx, point.EventID); err != nil {
		t.Fatalf("MarkAnalyticsPublished: %v", err)
	}
	pending, err = repository.PendingAnalytics(ctx, 10)
	if err != nil || len(pending) != 0 {
		t.Fatalf("expected published analytics to leave pending queue, pending=%#v err=%v", pending, err)
	}

	latest, err := repository.LatestByVehicle(ctx, point.VehicleID)
	if err != nil {
		t.Fatalf("LatestByVehicle: %v", err)
	}
	if latest.EventID != point.EventID || latest.SchemaVersion != point.SchemaVersion {
		t.Fatalf("unexpected latest point: %#v", latest)
	}

	next := point
	next.EventID = fmt.Sprintf("evt-integration-next-%d", suffix)
	next.OccurredAt = point.OccurredAt.Add(time.Minute)
	inserted, err = repository.SaveIfAbsent(ctx, next)
	if err != nil || !inserted {
		t.Fatalf("save next point inserted=%v err=%v", inserted, err)
	}
	t.Cleanup(func() {
		cleanupCtx, cleanupCancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cleanupCancel()
		_, _ = repository.pool.Exec(cleanupCtx, "DELETE FROM telemetry_analytics_outbox WHERE event_id = $1", next.EventID)
		_, _ = repository.pool.Exec(cleanupCtx, "DELETE FROM vehicle_telemetry WHERE event_id = $1", next.EventID)
		_, _ = repository.pool.Exec(cleanupCtx, "DELETE FROM telemetry_event_dedup WHERE event_id = $1", next.EventID)
	})

	previous, err := repository.PreviousByVehicle(ctx, point.VehicleID, next.OccurredAt)
	if err != nil {
		t.Fatalf("PreviousByVehicle: %v", err)
	}
	if previous.EventID != point.EventID {
		t.Fatalf("expected previous event %s, got %s", point.EventID, previous.EventID)
	}

	snapshot, err := repository.LatestFleet(ctx, 1000)
	if err != nil {
		t.Fatalf("LatestFleet: %v", err)
	}
	var found bool
	for _, snapshotPoint := range snapshot {
		if snapshotPoint.VehicleID == point.VehicleID {
			found = true
			if snapshotPoint.EventID != next.EventID {
				t.Fatalf("expected latest event %s, got %s", next.EventID, snapshotPoint.EventID)
			}
		}
	}
	if !found {
		t.Fatalf("expected vehicle %s in snapshot", point.VehicleID)
	}
}

func TestRepositoryRollsBackDedupOnBusinessIdentityConflict(t *testing.T) {
	port := os.Getenv("INTEGRATION_POSTGRES_PORT")
	if port == "" {
		port = "55432"
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	repository, err := NewTelemetryRepository(ctx, Config{
		Host: "localhost", Port: port, Database: "fleet_monitoring_test",
		User: "fleet", Password: "fleet", SSLMode: "disable",
	})
	if err != nil {
		t.Fatalf("connect repository: %v", err)
	}
	defer repository.Close()

	suffix := time.Now().UTC().UnixNano()
	first := domain.TelemetryPoint{
		EventID: fmt.Sprintf("evt-conflict-a-%d", suffix), SchemaVersion: 1,
		VehicleID: fmt.Sprintf("veh-conflict-%d", suffix), OccurredAt: time.Now().UTC(),
		Latitude: 4.62, Longitude: -74.08, SpeedKPH: 10, HeadingDegrees: 0,
		IgnitionOn: true, Source: "integration", ReceivedAt: time.Now().UTC(),
		Metadata: map[string]string{},
	}
	second := first
	second.EventID = fmt.Sprintf("evt-conflict-b-%d", suffix)
	t.Cleanup(func() {
		cleanupCtx, cleanupCancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cleanupCancel()
		_, _ = repository.pool.Exec(cleanupCtx, "DELETE FROM telemetry_analytics_outbox WHERE event_id IN ($1, $2)", first.EventID, second.EventID)
		_, _ = repository.pool.Exec(cleanupCtx, "DELETE FROM vehicle_telemetry WHERE vehicle_id = $1", first.VehicleID)
		_, _ = repository.pool.Exec(cleanupCtx, "DELETE FROM telemetry_event_dedup WHERE event_id IN ($1, $2)", first.EventID, second.EventID)
	})

	if inserted, err := repository.PersistWithAnalytics(ctx, first, domain.BuildTelemetryAnalytics(first, nil)); err != nil || !inserted {
		t.Fatalf("persist first inserted=%v err=%v", inserted, err)
	}
	if inserted, err := repository.PersistWithAnalytics(ctx, second, domain.BuildTelemetryAnalytics(second, nil)); err != domain.ErrTelemetryIdentityConflict || inserted {
		t.Fatalf("expected identity conflict, inserted=%v err=%v", inserted, err)
	}

	var dedupCount int
	if err := repository.pool.QueryRow(ctx,
		"SELECT count(*) FROM telemetry_event_dedup WHERE event_id = $1",
		second.EventID,
	).Scan(&dedupCount); err != nil {
		t.Fatalf("query dedup: %v", err)
	}
	if dedupCount != 0 {
		t.Fatalf("expected conflicting event dedup rollback, got %d rows", dedupCount)
	}
}

func TestRepositoryLatestReturnsDomainNotFound(t *testing.T) {
	port := os.Getenv("INTEGRATION_POSTGRES_PORT")
	if port == "" {
		port = "55432"
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	repository, err := NewTelemetryRepository(ctx, Config{
		Host:     "localhost",
		Port:     port,
		Database: "fleet_monitoring_test",
		User:     "fleet",
		Password: "fleet",
		SSLMode:  "disable",
	})
	if err != nil {
		t.Fatalf("connect repository: %v", err)
	}
	defer repository.Close()

	_, err = repository.LatestByVehicle(ctx, fmt.Sprintf("missing-%d", time.Now().UnixNano()))
	if err != domain.ErrTelemetryNotFound {
		t.Fatalf("expected ErrTelemetryNotFound, got %v", err)
	}
}

func TestRepositoryListsPersistedActiveGeofences(t *testing.T) {
	port := os.Getenv("INTEGRATION_POSTGRES_PORT")
	if port == "" {
		port = "55432"
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	repository, err := NewTelemetryRepository(ctx, Config{
		Host:     "localhost",
		Port:     port,
		Database: "fleet_monitoring_test",
		User:     "fleet",
		Password: "fleet",
		SSLMode:  "disable",
	})
	if err != nil {
		t.Fatalf("connect repository: %v", err)
	}
	defer repository.Close()

	critical, err := repository.ListActive(ctx, true)
	if err != nil {
		t.Fatalf("ListActive critical: %v", err)
	}
	if len(critical) != 2 {
		t.Fatalf("expected 2 critical geofences, got %d", len(critical))
	}
	for _, geofence := range critical {
		if !geofence.Active || !geofence.Critical {
			t.Fatalf("unexpected geofence: %#v", geofence)
		}
	}

	all, err := repository.ListActive(ctx, false)
	if err != nil {
		t.Fatalf("ListActive all: %v", err)
	}
	if len(all) < len(critical) {
		t.Fatalf("expected all active geofences to include critical geofences")
	}
}
