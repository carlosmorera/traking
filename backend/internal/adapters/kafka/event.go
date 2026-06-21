package kafka

import (
	"time"

	"github.com/carlos/fleet-monitoring/backend/internal/domain"
)

type telemetryEvent struct {
	EventID        string            `json:"eventId"`
	SchemaVersion  int               `json:"schemaVersion"`
	VehicleID      string            `json:"vehicleId"`
	DriverID       string            `json:"driverId,omitempty"`
	OccurredAt     time.Time         `json:"occurredAt"`
	Latitude       float64           `json:"latitude"`
	Longitude      float64           `json:"longitude"`
	SpeedKPH       float64           `json:"speedKph"`
	HeadingDegrees float64           `json:"headingDegrees"`
	IgnitionOn     bool              `json:"ignitionOn"`
	Source         string            `json:"source"`
	ReceivedAt     time.Time         `json:"receivedAt"`
	Metadata       map[string]string `json:"metadata"`
}

func eventFromDomain(point domain.TelemetryPoint) telemetryEvent {
	return telemetryEvent{
		EventID:        point.EventID,
		SchemaVersion:  point.SchemaVersion,
		VehicleID:      point.VehicleID,
		DriverID:       point.DriverID,
		OccurredAt:     point.OccurredAt,
		Latitude:       point.Latitude,
		Longitude:      point.Longitude,
		SpeedKPH:       point.SpeedKPH,
		HeadingDegrees: point.HeadingDegrees,
		IgnitionOn:     point.IgnitionOn,
		Source:         point.Source,
		ReceivedAt:     point.ReceivedAt,
		Metadata:       point.Metadata,
	}
}

func (event telemetryEvent) ToDomain() domain.TelemetryPoint {
	return domain.TelemetryPoint{
		EventID:        event.EventID,
		SchemaVersion:  event.SchemaVersion,
		VehicleID:      event.VehicleID,
		DriverID:       event.DriverID,
		OccurredAt:     event.OccurredAt,
		Latitude:       event.Latitude,
		Longitude:      event.Longitude,
		SpeedKPH:       event.SpeedKPH,
		HeadingDegrees: event.HeadingDegrees,
		IgnitionOn:     event.IgnitionOn,
		Source:         event.Source,
		ReceivedAt:     event.ReceivedAt,
		Metadata:       event.Metadata,
	}
}
