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

	"github.com/carlos/fleet-monitoring/backend/internal/domain"
	"github.com/carlos/fleet-monitoring/backend/internal/ports"
	"golang.org/x/text/unicode/norm"
)

var (
	minutesPattern       = regexp.MustCompile(`(?i)(\d+)\s*(min|minuto|minutos|minute|minutes)`)
	speedPattern         = regexp.MustCompile(`(?i)(\d+(?:[.,]\d+)?)\s*(km/h|kmh|kph|km)?`)
	ErrUnsupportedIntent = errors.New("unsupported agent intent")
	ErrInvalidAgentPlan  = errors.New("invalid agent plan")
)

type DeterministicPlanner struct{}

func NewDeterministicPlanner() *DeterministicPlanner {
	return &DeterministicPlanner{}
}

func (planner *DeterministicPlanner) Plan(_ context.Context, question string) (ports.AgentPlan, error) {
	normalized := normalizeQuestion(question)
	if normalized == "" {
		return ports.AgentPlan{}, ErrQuestionRequired
	}
	if containsFleetAnalyticsIntent(normalized) {
		return validateAgentPlan(ports.AgentPlan{
			Intent: ports.AgentIntentFleetAnalyticsSummary,
		})
	}
	if containsSpeedingIntent(normalized) {
		return validateAgentPlan(ports.AgentPlan{
			Intent: ports.AgentIntentSpeedingVehicles,
		})
	}
	if containsLowSpeedIntent(normalized) {
		return validateAgentPlan(ports.AgentPlan{
			Intent:   ports.AgentIntentLowSpeedVehicles,
			SpeedKPH: extractSpeedKPH(normalized, 10),
		})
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
	fallbackPlan, fallbackErr := planner.fallback.Plan(ctx, question)
	if fallbackErr == nil {
		return validateAgentPlan(fallbackPlan)
	}

	plan, err := planner.primary.Plan(ctx, question)
	if err == nil {
		return validateAgentPlan(plan)
	}
	return ports.AgentPlan{}, fallbackErr
}

type FleetQueryTool struct {
	queries   ports.FleetQueryRepository
	geofences ports.GeofenceRepository
}

func NewFleetQueryTool(queries ports.FleetQueryRepository, geofences ports.GeofenceRepository) *FleetQueryTool {
	return &FleetQueryTool{queries: queries, geofences: geofences}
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
	zones, err := tool.geofences.ListActive(ctx, plan.CriticalOnly)
	if err != nil {
		return nil, err
	}
	return tool.annotateGeofences(vehicles, zones, plan.CriticalOnly), nil
}

func (tool *FleetQueryTool) AnalyticsSummary(ctx context.Context) ([]ports.FleetAnalyticsSummary, error) {
	return tool.queries.FleetAnalyticsSummary(ctx, 20)
}

func (tool *FleetQueryTool) SpeedingVehicles(ctx context.Context) ([]ports.SpeedingVehicle, error) {
	return tool.queries.SpeedingVehicles(ctx, 30, 20)
}

func (tool *FleetQueryTool) LowSpeedVehicles(ctx context.Context, maxSpeedKPH float64) ([]ports.SpeedingVehicle, error) {
	return tool.queries.LowSpeedVehicles(ctx, maxSpeedKPH, 20)
}

type OperationalAgent struct {
	planner ports.AgentPlanner
	tool    ports.FleetTool
	now     func() time.Time
}

func NewOperationalAgent(queries ports.FleetQueryRepository, geofences ports.GeofenceRepository) *OperationalAgent {
	return NewOperationalAgentWithPlanner(NewDeterministicPlanner(), NewFleetQueryTool(queries, geofences))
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
	if plan.Intent == ports.AgentIntentFleetAnalyticsSummary {
		analytics, err := agent.tool.AnalyticsSummary(ctx)
		if err != nil {
			return ports.AgentAnswer{}, err
		}
		return ports.AgentAnswer{
			Question:    question,
			Answer:      fmt.Sprintf("Encontré métricas analíticas para %d vehículos.", len(analytics)),
			Intent:      string(plan.Intent),
			GeneratedAt: agent.now().UTC(),
			Vehicles:    []ports.StoppedVehicle{},
			Analytics:   analytics,
		}, nil
	}
	if plan.Intent == ports.AgentIntentSpeedingVehicles {
		speeding, err := agent.tool.SpeedingVehicles(ctx)
		if err != nil {
			return ports.AgentAnswer{}, err
		}
		answer := "No encontré vehículos con exceso de velocidad."
		if len(speeding) > 0 {
			answer = fmt.Sprintf("Encontré %d vehículos con exceso de velocidad.", len(speeding))
		}
		return ports.AgentAnswer{
			Question:    question,
			Answer:      answer,
			Intent:      string(plan.Intent),
			GeneratedAt: agent.now().UTC(),
			Vehicles:    []ports.StoppedVehicle{},
			Speeding:    speeding,
		}, nil
	}
	if plan.Intent == ports.AgentIntentLowSpeedVehicles {
		vehicles, err := agent.tool.LowSpeedVehicles(ctx, plan.SpeedKPH)
		if err != nil {
			return ports.AgentAnswer{}, err
		}
		answer := fmt.Sprintf("No encontré vehículos transitando a menos de %.1f km/h.", plan.SpeedKPH)
		if len(vehicles) > 0 {
			answer = fmt.Sprintf("Encontré %d vehículos transitando a menos de %.1f km/h.", len(vehicles), plan.SpeedKPH)
		}
		return ports.AgentAnswer{
			Question:    question,
			Answer:      answer,
			Intent:      string(plan.Intent),
			GeneratedAt: agent.now().UTC(),
			Vehicles:    []ports.StoppedVehicle{},
			LowSpeed:    vehicles,
		}, nil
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
	if plan.Intent == ports.AgentIntentFleetAnalyticsSummary {
		return plan, nil
	}
	if plan.Intent == ports.AgentIntentSpeedingVehicles {
		return plan, nil
	}
	if plan.Intent == ports.AgentIntentLowSpeedVehicles {
		if plan.SpeedKPH <= 0 || plan.SpeedKPH > 300 {
			return ports.AgentPlan{}, ErrInvalidAgentPlan
		}
		return plan, nil
	}
	if plan.Intent != ports.AgentIntentStoppedVehicles {
		return ports.AgentPlan{}, ErrUnsupportedIntent
	}
	if plan.MinimumStopped < time.Minute || plan.MinimumStopped > 24*time.Hour {
		return ports.AgentPlan{}, ErrInvalidAgentPlan
	}
	return plan, nil
}

func containsLowSpeedIntent(question string) bool {
	hasSpeed := strings.Contains(question, "velocidad") ||
		strings.Contains(question, "transit") ||
		strings.Contains(question, "circul") ||
		strings.Contains(question, "km") ||
		strings.Contains(question, "speed")
	hasLow := strings.Contains(question, "menos de") ||
		strings.Contains(question, "menor a") ||
		strings.Contains(question, "menor que") ||
		strings.Contains(question, "por debajo") ||
		strings.Contains(question, "debajo de") ||
		strings.Contains(question, "inferior a") ||
		strings.Contains(question, "lower than") ||
		strings.Contains(question, "under")
	return hasSpeed && hasLow
}

func containsSpeedingIntent(question string) bool {
	return strings.Contains(question, "exceso de velocidad") ||
		strings.Contains(question, "excesos de velocidad") ||
		strings.Contains(question, "sobre velocidad") ||
		strings.Contains(question, "sobrevelocidad") ||
		strings.Contains(question, "alta velocidad") ||
		strings.Contains(question, "speeding") ||
		strings.Contains(question, "overspeed")
}

func containsFleetAnalyticsIntent(question string) bool {
	return strings.Contains(question, "distancia") ||
		strings.Contains(question, "recorrid") ||
		strings.Contains(question, "tiempo detenido") ||
		strings.Contains(question, "metric") ||
		strings.Contains(question, "metrica") ||
		strings.Contains(question, "analitica") ||
		strings.Contains(question, "analytics") ||
		strings.Contains(question, "druid")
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

func extractSpeedKPH(question string, fallback float64) float64 {
	matches := speedPattern.FindStringSubmatch(question)
	if len(matches) < 2 {
		return fallback
	}
	normalized := strings.ReplaceAll(matches[1], ",", ".")
	value, err := strconv.ParseFloat(normalized, 64)
	if err != nil || value <= 0 || value > 300 {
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

func (tool *FleetQueryTool) annotateGeofences(
	vehicles []ports.StoppedVehicle,
	zones []domain.Geofence,
	criticalOnly bool,
) []ports.StoppedVehicle {
	result := make([]ports.StoppedVehicle, 0, len(vehicles))
	for _, vehicle := range vehicles {
		for _, zone := range zones {
			if zone.Contains(vehicle.Latitude, vehicle.Longitude) {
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
