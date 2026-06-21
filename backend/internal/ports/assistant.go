package ports

import (
	"context"
	"time"

	"github.com/carlos/fleet-monitoring/backend/internal/domain"
)

type AgentIntent string

const (
	AgentIntentStoppedVehicles AgentIntent = "stopped_vehicles"
)

type AgentPlan struct {
	Intent         AgentIntent
	MinimumStopped time.Duration
	CriticalOnly   bool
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

type AgentAnswer struct {
	Question    string           `json:"question"`
	Answer      string           `json:"answer"`
	Intent      string           `json:"intent"`
	GeneratedAt time.Time        `json:"generatedAt"`
	Vehicles    []StoppedVehicle `json:"vehicles"`
}

type OperationalAgent interface {
	Ask(ctx context.Context, question string) (AgentAnswer, error)
}

type FleetQueryRepository interface {
	StoppedVehicles(ctx context.Context, minimumStopped time.Duration) ([]StoppedVehicle, error)
}
