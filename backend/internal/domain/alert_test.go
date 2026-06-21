package domain

import (
	"testing"
	"time"
)

func TestBuildFleetAlertsEmitsTypedAlerts(t *testing.T) {
	point := TelemetryPoint{
		EventID:    "evt-alert",
		VehicleID:  "veh-1",
		OccurredAt: time.Date(2026, time.June, 21, 1, 0, 0, 0, time.UTC),
		SpeedKPH:   95,
		IgnitionOn: false,
	}

	alerts := BuildFleetAlerts(point)

	if len(alerts) != 2 {
		t.Fatalf("expected 2 alerts, got %d", len(alerts))
	}
	if alerts[0].Type != AlertTypeSpeeding || alerts[0].Severity != AlertSeverityCritical {
		t.Fatalf("unexpected speeding alert: %#v", alerts[0])
	}
	if alerts[1].Type != AlertTypeIgnitionOff || alerts[1].Severity != AlertSeverityWarning {
		t.Fatalf("unexpected ignition alert: %#v", alerts[1])
	}
}

func TestBuildFleetAlertsDoesNotTreatStoppedSampleAsAlert(t *testing.T) {
	alerts := BuildFleetAlerts(TelemetryPoint{
		EventID:    "evt-stopped",
		VehicleID:  "veh-1",
		OccurredAt: time.Now().UTC(),
		SpeedKPH:   0,
		IgnitionOn: true,
	})
	if len(alerts) != 0 {
		t.Fatalf("expected no alert for a single stopped sample, got %#v", alerts)
	}
}
