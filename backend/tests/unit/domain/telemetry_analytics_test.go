package domain_test

import (
	"math"
	"testing"
	"time"

	"github.com/carlos/fleet-monitoring/backend/internal/domain"
)

func TestBuildTelemetryAnalyticsCalculatesDistanceAndStoppedTime(t *testing.T) {
	previous := domain.TelemetryPoint{
		OccurredAt: time.Date(2026, time.June, 20, 20, 0, 0, 0, time.UTC),
		Latitude:   4.62,
		Longitude:  -74.08,
		SpeedKPH:   0,
	}
	current := domain.TelemetryPoint{
		EventID:       "evt-2",
		SchemaVersion: domain.CurrentTelemetrySchemaVersion,
		VehicleID:     "veh-1",
		OccurredAt:    previous.OccurredAt.Add(30 * time.Second),
		Latitude:      4.6201,
		Longitude:     -74.0801,
		SpeedKPH:      0,
	}

	event := domain.BuildTelemetryAnalytics(current, &previous)

	if event.DistanceMeters <= 0 || math.IsNaN(event.DistanceMeters) {
		t.Fatalf("expected positive distance, got %f", event.DistanceMeters)
	}
	if event.StoppedSeconds != 30 {
		t.Fatalf("expected 30 stopped seconds, got %f", event.StoppedSeconds)
	}
}

func TestBuildTelemetryAnalyticsCapsLongStoppedInterval(t *testing.T) {
	previous := domain.TelemetryPoint{
		OccurredAt: time.Date(2026, time.June, 20, 20, 0, 0, 0, time.UTC),
		SpeedKPH:   0,
	}
	current := domain.TelemetryPoint{
		OccurredAt: previous.OccurredAt.Add(time.Hour),
		SpeedKPH:   0,
	}

	event := domain.BuildTelemetryAnalytics(current, &previous)

	if event.StoppedSeconds != 300 {
		t.Fatalf("expected capped interval, got %f", event.StoppedSeconds)
	}
}

func TestBuildTelemetryAnalyticsDoesNotCountMovingIntervalAsStopped(t *testing.T) {
	previous := domain.TelemetryPoint{
		OccurredAt: time.Date(2026, time.June, 20, 20, 0, 0, 0, time.UTC),
		SpeedKPH:   20,
	}
	current := domain.TelemetryPoint{
		OccurredAt: previous.OccurredAt.Add(time.Minute),
		SpeedKPH:   0,
	}

	event := domain.BuildTelemetryAnalytics(current, &previous)

	if event.StoppedSeconds != 0 {
		t.Fatalf("expected no stopped interval, got %f", event.StoppedSeconds)
	}
}
