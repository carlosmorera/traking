package ports

import (
	"context"
	"time"

	"github.com/carlos/fleet-monitoring/backend/internal/domain"
)

type AgentIntent string

const (
	AgentIntentStoppedVehicles       AgentIntent = "stopped_vehicles"
	AgentIntentFleetAnalyticsSummary AgentIntent = "fleet_analytics_summary"
	AgentIntentSpeedingVehicles      AgentIntent = "speeding_vehicles"
	AgentIntentLowSpeedVehicles      AgentIntent = "low_speed_vehicles"
)

type AgentPlan struct {
	Intent         AgentIntent
	MinimumStopped time.Duration
	CriticalOnly   bool
	SpeedKPH       float64
}

// AgentPlanner translates language into a typed, allow-listed plan. LLM
// adapters may implement this port, but they cannot emit SQL or arbitrary tool
// names because the application accepts only known AgentIntent values.
type AgentPlanner interface {
	Plan(ctx context.Context, question string) (AgentPlan, error)
}

// FleetTool executes a validated operational plan against fleet data. Its
// output remains domain-shaped, keeping query languages and storage details in
// outbound adapters.
type FleetTool interface {
	Execute(ctx context.Context, plan AgentPlan) ([]StoppedVehicle, error)
	AnalyticsSummary(ctx context.Context) ([]FleetAnalyticsSummary, error)
	SpeedingVehicles(ctx context.Context) ([]SpeedingVehicle, error)
	LowSpeedVehicles(ctx context.Context, maxSpeedKPH float64) ([]SpeedingVehicle, error)
}

// GeofenceRepository provides active zones used by operational tools. Keeping
// this behind a port removes hardcoded coordinates from application services
// and allows an administrative UI to be added without changing agent logic.
type GeofenceRepository interface {
	ListActive(ctx context.Context, criticalOnly bool) ([]domain.Geofence, error)
}

type StoppedVehicle struct {
	VehicleID      string    `json:"vehicleId"`
	DriverID       string    `json:"driverId,omitempty"`
	Latitude       float64   `json:"latitude"`
	Longitude      float64   `json:"longitude"`
	StoppedMinutes float64   `json:"stoppedMinutes"`
	LastMovementAt time.Time `json:"lastMovementAt"`
	LastSeenAt     time.Time `json:"lastSeenAt"`
	CriticalZone   string    `json:"criticalZone,omitempty"`
}

type FleetAnalyticsSummary struct {
	VehicleID      string  `json:"vehicleId"`
	Events         int64   `json:"events"`
	DistanceMeters float64 `json:"distanceMeters"`
	StoppedSeconds float64 `json:"stoppedSeconds"`
	MaxSpeedKPH    float64 `json:"maxSpeedKph"`
}

type SpeedingVehicle struct {
	VehicleID  string    `json:"vehicleId"`
	DriverID   string    `json:"driverId,omitempty"`
	Latitude   float64   `json:"latitude"`
	Longitude  float64   `json:"longitude"`
	SpeedKPH   float64   `json:"speedKph"`
	OccurredAt time.Time `json:"occurredAt"`
	EventID    string    `json:"eventId"`
}

type AgentAnswer struct {
	Question    string                  `json:"question"`
	Answer      string                  `json:"answer"`
	Intent      string                  `json:"intent"`
	GeneratedAt time.Time               `json:"generatedAt"`
	Vehicles    []StoppedVehicle        `json:"vehicles"`
	Analytics   []FleetAnalyticsSummary `json:"analytics,omitempty"`
	Speeding    []SpeedingVehicle       `json:"speeding,omitempty"`
	LowSpeed    []SpeedingVehicle       `json:"lowSpeed,omitempty"`
}

type OperationalAgent interface {
	Ask(ctx context.Context, question string) (AgentAnswer, error)
}

type FleetQueryRepository interface {
	StoppedVehicles(ctx context.Context, minimumStopped time.Duration) ([]StoppedVehicle, error)
	FleetAnalyticsSummary(ctx context.Context, limit int) ([]FleetAnalyticsSummary, error)
	SpeedingVehicles(ctx context.Context, minimumSpeedKPH float64, limit int) ([]SpeedingVehicle, error)
	LowSpeedVehicles(ctx context.Context, maxSpeedKPH float64, limit int) ([]SpeedingVehicle, error)
}
