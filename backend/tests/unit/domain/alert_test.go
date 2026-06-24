package domain_test

import (
	"testing"
	"time"

	"github.com/carlos/fleet-monitoring/backend/internal/domain"
)

func TestBuildFleetAlertsEmitsTypedAlerts(t *testing.T) {
	point := domain.TelemetryPoint{
		EventID:    "evt-alert",
		VehicleID:  "veh-1",
		OccurredAt: time.Date(2026, time.June, 21, 1, 0, 0, 0, time.UTC),
		SpeedKPH:   31,
		IgnitionOn: false,
	}

	alerts := domain.BuildFleetAlerts(point)

	if len(alerts) != 2 {
		t.Fatalf("expected 2 alerts, got %d", len(alerts))
	}
	if alerts[0].Type != domain.AlertTypeSpeeding || alerts[0].Severity != domain.AlertSeverityCritical {
		t.Fatalf("unexpected speeding alert: %#v", alerts[0])
	}
	if alerts[1].Type != domain.AlertTypeIgnitionOff || alerts[1].Severity != domain.AlertSeverityWarning {
		t.Fatalf("unexpected ignition alert: %#v", alerts[1])
	}
}

func TestBuildFleetAlertsDoesNotTreatStoppedSampleAsAlert(t *testing.T) {
	alerts := domain.BuildFleetAlerts(domain.TelemetryPoint{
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

func TestBuildFleetAlertsUsesConfiguredSpeedLimit(t *testing.T) {
	point := domain.TelemetryPoint{
		EventID:    "evt-alert",
		VehicleID:  "veh-1",
		OccurredAt: time.Now().UTC(),
		SpeedKPH:   35,
		IgnitionOn: true,
	}

	noAlert := domain.BuildFleetAlertsWithPolicy(point, domain.AlertPolicy{SpeedLimitKPH: 40})
	if len(noAlert) != 0 {
		t.Fatalf("expected no alert above configured 40 threshold, got %#v", noAlert)
	}

	alerts := domain.BuildFleetAlertsWithPolicy(point, domain.AlertPolicy{SpeedLimitKPH: 30})
	if len(alerts) != 1 || alerts[0].Type != domain.AlertTypeSpeeding {
		t.Fatalf("expected speeding alert above configured 30 threshold, got %#v", alerts)
	}
}
