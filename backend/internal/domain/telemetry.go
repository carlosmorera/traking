package domain

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"
)

var (
	ErrInvalidEventID            = errors.New("event id is required")
	ErrInvalidSchema             = errors.New("unsupported telemetry schema version")
	ErrInvalidVehicleID          = errors.New("vehicle id is required")
	ErrInvalidLatitude           = errors.New("latitude must be between -90 and 90")
	ErrInvalidLongitude          = errors.New("longitude must be between -180 and 180")
	ErrInvalidSpeed              = errors.New("speed cannot be negative")
	ErrInvalidHeading            = errors.New("heading must be between 0 and 360")
	ErrInvalidTimestamp          = errors.New("occurred_at is required")
	ErrTelemetryNotFound         = errors.New("telemetry not found")
	ErrTelemetryIdentityConflict = errors.New("telemetry_identity_conflict")
)

const CurrentTelemetrySchemaVersion = 1

type TelemetryPoint struct {
	EventID        string
	SchemaVersion  int
	VehicleID      string
	DriverID       string
	OccurredAt     time.Time
	Latitude       float64
	Longitude      float64
	SpeedKPH       float64
	HeadingDegrees float64
	IgnitionOn     bool
	Source         string
	ReceivedAt     time.Time
	Metadata       map[string]string
}

// WithCompatibleIdentity preserves compatibility with clients created before
// event versioning. A deterministic identifier is derived from the original
// business key so a retried legacy payload remains idempotent.
func (point TelemetryPoint) WithCompatibleIdentity() TelemetryPoint {
	if point.SchemaVersion == 0 {
		point.SchemaVersion = CurrentTelemetrySchemaVersion
	}
	if strings.TrimSpace(point.EventID) == "" && strings.TrimSpace(point.VehicleID) != "" && !point.OccurredAt.IsZero() {
		identity := fmt.Sprintf("%s|%s", strings.TrimSpace(point.VehicleID), point.OccurredAt.UTC().Format(time.RFC3339Nano))
		point.EventID = fmt.Sprintf("legacy-%x", sha256.Sum256([]byte(identity)))
	}
	return point
}

// Validate protects the telemetry boundary from corrupt coordinates before the
// data reaches persistence or analytic streams, where bad points are expensive
// to repair and can poison real-time dashboards.
func (point TelemetryPoint) Validate(now time.Time) error {
	if strings.TrimSpace(point.EventID) == "" {
		return ErrInvalidEventID
	}
	if point.SchemaVersion != CurrentTelemetrySchemaVersion {
		return ErrInvalidSchema
	}
	if strings.TrimSpace(point.VehicleID) == "" {
		return ErrInvalidVehicleID
	}
	if point.OccurredAt.IsZero() {
		return ErrInvalidTimestamp
	}
	if math.IsNaN(point.Latitude) || point.Latitude < -90 || point.Latitude > 90 {
		return ErrInvalidLatitude
	}
	if math.IsNaN(point.Longitude) || point.Longitude < -180 || point.Longitude > 180 {
		return ErrInvalidLongitude
	}
	if math.IsNaN(point.SpeedKPH) || point.SpeedKPH < 0 {
		return ErrInvalidSpeed
	}
	if math.IsNaN(point.HeadingDegrees) || point.HeadingDegrees < 0 || point.HeadingDegrees > 360 {
		return ErrInvalidHeading
	}
	if point.OccurredAt.After(now.Add(5 * time.Minute)) {
		return ErrInvalidTimestamp
	}
	return nil
}
