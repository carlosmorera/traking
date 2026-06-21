package domain

import "time"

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
