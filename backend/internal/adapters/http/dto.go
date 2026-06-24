package http

import (
	"time"

	"github.com/carlos/fleet-monitoring/backend/internal/domain"
)

type assistantRequest struct {
	Question string `json:"question"`
}

type alertPolicyRequest struct {
	SpeedLimitKPH float64 `json:"speedLimitKph"`
}

type alertPolicyResponse struct {
	SpeedLimitKPH float64 `json:"speedLimitKph"`
}

type telemetryBulkRequest struct {
	Telemetry []telemetryRequest `json:"telemetry"`
}

type telemetryAcceptedResponse struct {
	EventID       string `json:"eventId"`
	SchemaVersion int    `json:"schemaVersion"`
	Status        string `json:"status"`
}

type telemetryBulkResponse struct {
	Results []telemetryBulkResult `json:"results"`
}

type fleetSnapshotResponse struct {
	Vehicles []telemetryResponse `json:"vehicles"`
}

type fleetAlertResponse struct {
	ID          string    `json:"id"`
	Type        string    `json:"type"`
	Severity    string    `json:"severity"`
	VehicleID   string    `json:"vehicleId"`
	OccurredAt  time.Time `json:"occurredAt"`
	Message     string    `json:"message"`
	TelemetryID string    `json:"telemetryId"`
}

type telemetryBulkResult struct {
	EventID       string `json:"eventId,omitempty"`
	SchemaVersion int    `json:"schemaVersion,omitempty"`
	Status        string `json:"status"`
	Error         string `json:"error,omitempty"`
}

type telemetryRequest struct {
	EventID        string            `json:"eventId"`
	SchemaVersion  int               `json:"schemaVersion"`
	VehicleID      string            `json:"vehicleId"`
	DriverID       string            `json:"driverId"`
	OccurredAt     time.Time         `json:"occurredAt"`
	Latitude       float64           `json:"latitude"`
	Longitude      float64           `json:"longitude"`
	SpeedKPH       float64           `json:"speedKph"`
	HeadingDegrees float64           `json:"headingDegrees"`
	IgnitionOn     bool              `json:"ignitionOn"`
	Source         string            `json:"source"`
	Metadata       map[string]string `json:"metadata"`
}

type telemetryResponse struct {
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

func (request telemetryRequest) toDomain() domain.TelemetryPoint {
	return domain.TelemetryPoint{
		EventID:        request.EventID,
		SchemaVersion:  request.SchemaVersion,
		VehicleID:      request.VehicleID,
		DriverID:       request.DriverID,
		OccurredAt:     request.OccurredAt,
		Latitude:       request.Latitude,
		Longitude:      request.Longitude,
		SpeedKPH:       request.SpeedKPH,
		HeadingDegrees: request.HeadingDegrees,
		IgnitionOn:     request.IgnitionOn,
		Source:         request.Source,
		Metadata:       request.Metadata,
	}
}

func telemetryFromDomain(point domain.TelemetryPoint) telemetryResponse {
	return telemetryResponse{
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

func alertFromDomain(alert domain.FleetAlert) fleetAlertResponse {
	return fleetAlertResponse{
		ID:          alert.ID,
		Type:        string(alert.Type),
		Severity:    string(alert.Severity),
		VehicleID:   alert.VehicleID,
		OccurredAt:  alert.OccurredAt,
		Message:     alert.Message,
		TelemetryID: alert.TelemetryID,
	}
}
