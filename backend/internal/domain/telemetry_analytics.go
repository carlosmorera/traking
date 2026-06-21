package domain

import (
	"math"
	"time"
)

type TelemetryAnalyticsEvent struct {
	EventID        string
	SchemaVersion  int
	VehicleID      string
	DriverID       string
	OccurredAt     time.Time
	SpeedKPH       float64
	IgnitionOn     bool
	Source         string
	DistanceMeters float64
	StoppedSeconds float64
}

const maxAnalyticsInterval = 5 * time.Minute

// BuildTelemetryAnalytics derives metrics for the interval ending at current.
// Long gaps are capped because missing GPS samples must not be interpreted as
// continuous stopped time, and out-of-order samples contribute no interval.
func BuildTelemetryAnalytics(current TelemetryPoint, previous *TelemetryPoint) TelemetryAnalyticsEvent {
	event := TelemetryAnalyticsEvent{
		EventID:       current.EventID,
		SchemaVersion: current.SchemaVersion,
		VehicleID:     current.VehicleID,
		DriverID:      current.DriverID,
		OccurredAt:    current.OccurredAt,
		SpeedKPH:      current.SpeedKPH,
		IgnitionOn:    current.IgnitionOn,
		Source:        current.Source,
	}
	if previous == nil {
		return event
	}

	interval := current.OccurredAt.Sub(previous.OccurredAt)
	if interval <= 0 {
		return event
	}
	if interval > maxAnalyticsInterval {
		interval = maxAnalyticsInterval
	}
	event.DistanceMeters = haversineMeters(
		previous.Latitude,
		previous.Longitude,
		current.Latitude,
		current.Longitude,
	)
	if current.SpeedKPH <= 1 && previous.SpeedKPH <= 1 {
		event.StoppedSeconds = interval.Seconds()
	}
	return event
}

func haversineMeters(latitudeA, longitudeA, latitudeB, longitudeB float64) float64 {
	const earthRadiusMeters = 6371000
	toRadians := func(value float64) float64 { return value * math.Pi / 180 }
	latitudeDelta := toRadians(latitudeB - latitudeA)
	longitudeDelta := toRadians(longitudeB - longitudeA)
	a := math.Sin(latitudeDelta/2)*math.Sin(latitudeDelta/2) +
		math.Cos(toRadians(latitudeA))*math.Cos(toRadians(latitudeB))*
			math.Sin(longitudeDelta/2)*math.Sin(longitudeDelta/2)
	return earthRadiusMeters * 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
}
