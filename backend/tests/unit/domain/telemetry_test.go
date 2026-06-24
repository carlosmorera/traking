package domain_test

import (
	"testing"
	"time"

	"github.com/carlos/fleet-monitoring/backend/internal/domain"
)

func TestTelemetryPointValidateRejectsInvalidCoordinates(t *testing.T) {
	point := domain.TelemetryPoint{
		EventID:        "evt-1",
		SchemaVersion:  domain.CurrentTelemetrySchemaVersion,
		VehicleID:      "veh-1",
		OccurredAt:     time.Now().UTC(),
		Latitude:       120,
		Longitude:      -74,
		SpeedKPH:       10,
		HeadingDegrees: 90,
	}

	if err := point.Validate(time.Now().UTC()); err != domain.ErrInvalidLatitude {
		t.Fatalf("expected ErrInvalidLatitude, got %v", err)
	}
}

func TestTelemetryPointValidateAcceptsValidPoint(t *testing.T) {
	point := domain.TelemetryPoint{
		EventID:        "evt-1",
		SchemaVersion:  domain.CurrentTelemetrySchemaVersion,
		VehicleID:      "veh-1",
		OccurredAt:     time.Now().UTC(),
		Latitude:       4.7,
		Longitude:      -74,
		SpeedKPH:       10,
		HeadingDegrees: 90,
	}

	if err := point.Validate(time.Now().UTC()); err != nil {
		t.Fatalf("expected valid point, got %v", err)
	}
}

func TestTelemetryPointValidateRejectsMissingEventID(t *testing.T) {
	point := domain.TelemetryPoint{
		SchemaVersion:  domain.CurrentTelemetrySchemaVersion,
		VehicleID:      "veh-1",
		OccurredAt:     time.Now().UTC(),
		Latitude:       4.7,
		Longitude:      -74,
		HeadingDegrees: 90,
	}

	if err := point.Validate(time.Now().UTC()); err != domain.ErrInvalidEventID {
		t.Fatalf("expected ErrInvalidEventID, got %v", err)
	}
}

func TestTelemetryPointValidateRejectsUnsupportedSchema(t *testing.T) {
	point := domain.TelemetryPoint{
		EventID:        "evt-1",
		SchemaVersion:  domain.CurrentTelemetrySchemaVersion + 1,
		VehicleID:      "veh-1",
		OccurredAt:     time.Now().UTC(),
		Latitude:       4.7,
		Longitude:      -74,
		HeadingDegrees: 90,
	}

	if err := point.Validate(time.Now().UTC()); err != domain.ErrInvalidSchema {
		t.Fatalf("expected ErrInvalidSchema, got %v", err)
	}
}

func TestTelemetryPointWithCompatibleIdentityIsDeterministic(t *testing.T) {
	occurredAt := time.Date(2026, time.June, 20, 20, 0, 0, 0, time.UTC)
	point := domain.TelemetryPoint{VehicleID: "veh-1", OccurredAt: occurredAt}

	first := point.WithCompatibleIdentity()
	second := point.WithCompatibleIdentity()

	if first.EventID == "" || first.EventID != second.EventID {
		t.Fatalf("expected deterministic event id, got %q and %q", first.EventID, second.EventID)
	}
	if first.SchemaVersion != domain.CurrentTelemetrySchemaVersion {
		t.Fatalf("expected schema version %d, got %d", domain.CurrentTelemetrySchemaVersion, first.SchemaVersion)
	}
}
