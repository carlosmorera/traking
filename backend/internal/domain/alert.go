package domain

import (
	"fmt"
	"time"
)

type AlertType string

const (
	AlertTypeSpeeding    AlertType = "speeding"
	AlertTypeIgnitionOff AlertType = "ignition_off"
)

type AlertSeverity string

const (
	AlertSeverityWarning  AlertSeverity = "warning"
	AlertSeverityCritical AlertSeverity = "critical"
)

type FleetAlert struct {
	ID          string
	Type        AlertType
	Severity    AlertSeverity
	VehicleID   string
	OccurredAt  time.Time
	Message     string
	TelemetryID string
}

const DefaultSpeedLimitKPH = 30

type AlertPolicy struct {
	SpeedLimitKPH float64
}

func DefaultAlertPolicy() AlertPolicy {
	return AlertPolicy{SpeedLimitKPH: DefaultSpeedLimitKPH}
}

func (policy AlertPolicy) Normalize() AlertPolicy {
	if policy.SpeedLimitKPH <= 0 {
		policy.SpeedLimitKPH = DefaultSpeedLimitKPH
	}
	return policy
}

func (policy AlertPolicy) Validate() error {
	if policy.SpeedLimitKPH <= 0 || policy.SpeedLimitKPH > 300 {
		return ErrInvalidSpeed
	}
	return nil
}

// BuildFleetAlerts evaluates rules that are valid from a single persisted
// telemetry point. Stateful rules such as prolonged stops belong in a separate
// detector because one zero-speed sample is not sufficient evidence.
func BuildFleetAlerts(point TelemetryPoint) []FleetAlert {
	return BuildFleetAlertsWithPolicy(point, DefaultAlertPolicy())
}

func BuildFleetAlertsWithPolicy(point TelemetryPoint, policy AlertPolicy) []FleetAlert {
	policy = policy.Normalize()
	alerts := make([]FleetAlert, 0, 2)
	if point.SpeedKPH > policy.SpeedLimitKPH {
		alerts = append(alerts, FleetAlert{
			ID:          fmt.Sprintf("%s:%s", point.EventID, AlertTypeSpeeding),
			Type:        AlertTypeSpeeding,
			Severity:    AlertSeverityCritical,
			VehicleID:   point.VehicleID,
			OccurredAt:  point.OccurredAt,
			Message:     fmt.Sprintf("Exceso de velocidad: %.1f km/h", point.SpeedKPH),
			TelemetryID: point.EventID,
		})
	}
	if !point.IgnitionOn {
		alerts = append(alerts, FleetAlert{
			ID:          fmt.Sprintf("%s:%s", point.EventID, AlertTypeIgnitionOff),
			Type:        AlertTypeIgnitionOff,
			Severity:    AlertSeverityWarning,
			VehicleID:   point.VehicleID,
			OccurredAt:  point.OccurredAt,
			Message:     "Ignicion apagada",
			TelemetryID: point.EventID,
		})
	}
	return alerts
}
