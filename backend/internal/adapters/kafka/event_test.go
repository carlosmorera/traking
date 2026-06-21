package kafka

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/carlos/fleet-monitoring/backend/internal/domain"
)

func TestTelemetryMessageCarriesIdentityAndRoundTrips(t *testing.T) {
	point := domain.TelemetryPoint{
		EventID:        "evt-round-trip",
		SchemaVersion:  domain.CurrentTelemetrySchemaVersion,
		VehicleID:      "veh-1",
		OccurredAt:     time.Date(2026, time.June, 20, 20, 0, 0, 0, time.UTC),
		Latitude:       4.62,
		Longitude:      -74.08,
		HeadingDegrees: 90,
		Metadata:       map[string]string{"source": "test"},
	}

	message, err := telemetryMessage(point)
	if err != nil {
		t.Fatalf("telemetryMessage returned error: %v", err)
	}
	if string(message.Key) != point.VehicleID {
		t.Fatalf("expected vehicle key %q, got %q", point.VehicleID, message.Key)
	}

	var event telemetryEvent
	if err := json.Unmarshal(message.Value, &event); err != nil {
		t.Fatalf("unmarshal event: %v", err)
	}
	roundTrip := event.ToDomain()
	if roundTrip.EventID != point.EventID || roundTrip.SchemaVersion != point.SchemaVersion {
		t.Fatalf("identity changed during round trip: %#v", roundTrip)
	}
}
