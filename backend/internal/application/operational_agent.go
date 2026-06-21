package application

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/carlos/fleet-monitoring/backend/internal/ports"
	"golang.org/x/text/unicode/norm"
)

var (
	minutesPattern       = regexp.MustCompile(`(?i)(\d+)\s*(min|minuto|minutos|minute|minutes)`)
	ErrUnsupportedIntent = errors.New("unsupported agent intent")
	ErrInvalidAgentPlan  = errors.New("invalid agent plan")
)

type CriticalZone struct {
	Name         string
	MinLatitude  float64
	MaxLatitude  float64
	MinLongitude float64
	MaxLongitude float64
}

type DeterministicPlanner struct{}

func NewDeterministicPlanner() *DeterministicPlanner {
	return &DeterministicPlanner{}
}

func (planner *DeterministicPlanner) Plan(_ context.Context, question string) (ports.AgentPlan, error) {
	normalized := normalizeQuestion(question)
	if normalized == "" {
		return ports.AgentPlan{}, ErrQuestionRequired
	}
	if !containsStoppedVehicleIntent(normalized) {
		return ports.AgentPlan{}, ErrUnsupportedIntent
	}

	return validateAgentPlan(ports.AgentPlan{
		Intent:         ports.AgentIntentStoppedVehicles,
		MinimumStopped: time.Duration(extractMinutes(normalized, 20)) * time.Minute,
		CriticalOnly:   containsCriticalZone(normalized),
	})
}

type FallbackPlanner struct {
	primary  ports.AgentPlanner
	fallback ports.AgentPlanner
}

func NewFallbackPlanner(primary, fallback ports.AgentPlanner) *FallbackPlanner {
	return &FallbackPlanner{primary: primary, fallback: fallback}
}

func (planner *FallbackPlanner) Plan(ctx context.Context, question string) (ports.AgentPlan, error) {
	plan, err := planner.primary.Plan(ctx, question)
	if err == nil {
		return validateAgentPlan(plan)
	}
	return planner.fallback.Plan(ctx, question)
}

type FleetQueryTool struct {
	queries       ports.FleetQueryRepository
	criticalZones []CriticalZone
}

func NewFleetQueryTool(queries ports.FleetQueryRepository) *FleetQueryTool {
	return &FleetQueryTool{
		queries: queries,
		criticalZones: []CriticalZone{
			{Name: "Bogota Centro", MinLatitude: 4.58, MaxLatitude: 4.66, MinLongitude: -74.12, MaxLongitude: -74.04},
			{Name: "Corredor Calle 80", MinLatitude: 4.66, MaxLatitude: 4.74, MinLongitude: -74.16, MaxLongitude: -74.04},
		},
	}
}

func (tool *FleetQueryTool) Execute(ctx context.Context, plan ports.AgentPlan) ([]ports.StoppedVehicle, error) {
	plan, err := validateAgentPlan(plan)
	if err != nil {
		return nil, err
	}
	if plan.Intent != ports.AgentIntentStoppedVehicles {
		return nil, ErrUnsupportedIntent
	}

	vehicles, err := tool.queries.StoppedVehicles(ctx, plan.MinimumStopped)
	if err != nil {
		return nil, err
	}
	return tool.annotateCriticalZones(vehicles, plan.CriticalOnly), nil
}

type OperationalAgent struct {
	planner ports.AgentPlanner
	tool    ports.FleetTool
	now     func() time.Time
}

func NewOperationalAgent(queries ports.FleetQueryRepository) *OperationalAgent {
	return NewOperationalAgentWithPlanner(NewDeterministicPlanner(), NewFleetQueryTool(queries))
}

func NewOperationalAgentWithPlanner(planner ports.AgentPlanner, tool ports.FleetTool) *OperationalAgent {
	return &OperationalAgent{planner: planner, tool: tool, now: time.Now}
}

// Ask orchestrates a typed plan and an allow-listed fleet tool. Neither planner
// output nor user text can reach SQL; only validated AgentPlan values cross the
// application boundary.
func (agent *OperationalAgent) Ask(ctx context.Context, question string) (ports.AgentAnswer, error) {
	plan, err := agent.planner.Plan(ctx, question)
	if err != nil {
		return ports.AgentAnswer{}, err
	}
	plan, err = validateAgentPlan(plan)
	if err != nil {
		return ports.AgentAnswer{}, err
	}
	vehicles, err := agent.tool.Execute(ctx, plan)
	if err != nil {
		return ports.AgentAnswer{}, err
	}

	minimumMinutes := int(plan.MinimumStopped.Minutes())
	answer := fmt.Sprintf("Encontré %d vehículos detenidos por más de %d minutos.", len(vehicles), minimumMinutes)
	if plan.CriticalOnly {
		answer = fmt.Sprintf("Encontré %d vehículos detenidos por más de %d minutos dentro de zonas críticas.", len(vehicles), minimumMinutes)
	}

	return ports.AgentAnswer{
		Question:    question,
		Answer:      answer,
		Intent:      string(plan.Intent),
		GeneratedAt: agent.now().UTC(),
		Vehicles:    vehicles,
	}, nil
}

func validateAgentPlan(plan ports.AgentPlan) (ports.AgentPlan, error) {
	if plan.Intent != ports.AgentIntentStoppedVehicles {
		return ports.AgentPlan{}, ErrUnsupportedIntent
	}
	if plan.MinimumStopped < time.Minute || plan.MinimumStopped > 24*time.Hour {
		return ports.AgentPlan{}, ErrInvalidAgentPlan
	}
	return plan, nil
}

func extractMinutes(question string, fallback int) int {
	matches := minutesPattern.FindStringSubmatch(question)
	if len(matches) < 2 {
		return fallback
	}
	value, err := strconv.Atoi(matches[1])
	if err != nil || value <= 0 || value > 1440 {
		return fallback
	}
	return value
}

func containsStoppedVehicleIntent(question string) bool {
	stopped := strings.Contains(question, "detenid") ||
		strings.Contains(question, "parad") ||
		strings.Contains(question, "stopped") ||
		strings.Contains(question, "idle")
	vehicle := strings.Contains(question, "vehicul") ||
		strings.Contains(question, "vehicle") ||
		strings.Contains(question, "flota") ||
		strings.Contains(question, "fleet")
	return stopped && vehicle
}

func containsCriticalZone(question string) bool {
	return strings.Contains(question, "critica") ||
		strings.Contains(question, "crítica") ||
		strings.Contains(question, "critical")
}

func normalizeQuestion(question string) string {
	decomposed := norm.NFD.String(strings.ToLower(strings.TrimSpace(question)))
	return strings.Map(func(character rune) rune {
		if unicode.Is(unicode.Mn, character) {
			return -1
		}
		return character
	}, decomposed)
}

func (tool *FleetQueryTool) annotateCriticalZones(vehicles []ports.StoppedVehicle, criticalOnly bool) []ports.StoppedVehicle {
	result := make([]ports.StoppedVehicle, 0, len(vehicles))
	for _, vehicle := range vehicles {
		for _, zone := range tool.criticalZones {
			if vehicle.Latitude >= zone.MinLatitude && vehicle.Latitude <= zone.MaxLatitude &&
				vehicle.Longitude >= zone.MinLongitude && vehicle.Longitude <= zone.MaxLongitude {
				vehicle.CriticalZone = zone.Name
				break
			}
		}
		if criticalOnly && vehicle.CriticalZone == "" {
			continue
		}
		result = append(result, vehicle)
	}
	return result
}
