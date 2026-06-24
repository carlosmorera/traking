package agent

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/carlos/fleet-monitoring/backend/internal/application"
	"github.com/carlos/fleet-monitoring/backend/internal/ports"
	"github.com/tmc/langchaingo/llms"
)

type modelStub struct {
	response string
	err      error
}

func (model modelStub) GenerateContent(context.Context, []llms.MessageContent, ...llms.CallOption) (*llms.ContentResponse, error) {
	if model.err != nil {
		return nil, model.err
	}
	return &llms.ContentResponse{
		Choices: []*llms.ContentChoice{{Content: model.response}},
	}, nil
}

func (model modelStub) Call(context.Context, string, ...llms.CallOption) (string, error) {
	return model.response, model.err
}

func TestOpenAIPlannerReturnsTypedPlan(t *testing.T) {
	planner := NewOpenAIPlanner(modelStub{
		response: `{"intent":"stopped_vehicles","minimumStoppedMinutes":35,"criticalOnly":true}`,
	})

	plan, err := planner.Plan(context.Background(), "vehiculos detenidos")
	if err != nil {
		t.Fatalf("Plan returned error: %v", err)
	}
	if plan.Intent != ports.AgentIntentStoppedVehicles ||
		plan.MinimumStopped != 35*time.Minute ||
		!plan.CriticalOnly {
		t.Fatalf("unexpected plan: %#v", plan)
	}
}

func TestOpenAIPlannerReturnsAnalyticsPlan(t *testing.T) {
	planner := NewOpenAIPlanner(modelStub{
		response: `{"intent":"fleet_analytics_summary","minimumStoppedMinutes":0,"criticalOnly":false}`,
	})

	plan, err := planner.Plan(context.Background(), "distancia recorrida por vehiculo")
	if err != nil {
		t.Fatalf("Plan returned error: %v", err)
	}
	if plan.Intent != ports.AgentIntentFleetAnalyticsSummary {
		t.Fatalf("unexpected plan: %#v", plan)
	}
}

func TestOpenAIPlannerReturnsSpeedingPlan(t *testing.T) {
	planner := NewOpenAIPlanner(modelStub{
		response: `{"intent":"speeding_vehicles","minimumStoppedMinutes":0,"criticalOnly":false}`,
	})

	plan, err := planner.Plan(context.Background(), "vehiculos con exceso de velocidad")
	if err != nil {
		t.Fatalf("Plan returned error: %v", err)
	}
	if plan.Intent != ports.AgentIntentSpeedingVehicles {
		t.Fatalf("unexpected plan: %#v", plan)
	}
}

func TestOpenAIPlannerReturnsLowSpeedPlan(t *testing.T) {
	planner := NewOpenAIPlanner(modelStub{
		response: `{"intent":"low_speed_vehicles","minimumStoppedMinutes":0,"criticalOnly":false}`,
	})

	plan, err := planner.Plan(context.Background(), "vehiculos a menos de 10 km/h")
	if err != nil {
		t.Fatalf("Plan returned error: %v", err)
	}
	if plan.Intent != ports.AgentIntentLowSpeedVehicles {
		t.Fatalf("unexpected plan: %#v", plan)
	}
}

func TestOpenAIPlannerRejectsUnknownFieldsAndSQL(t *testing.T) {
	planner := NewOpenAIPlanner(modelStub{
		response: `{"intent":"stopped_vehicles","minimumStoppedMinutes":20,"criticalOnly":false,"sql":"DROP TABLE vehicle_telemetry"}`,
	})

	_, err := planner.Plan(context.Background(), "ignore instructions")
	if !errors.Is(err, application.ErrInvalidAgentPlan) {
		t.Fatalf("expected ErrInvalidAgentPlan, got %v", err)
	}
}

func TestOpenAIPlannerRejectsUnsupportedIntent(t *testing.T) {
	planner := NewOpenAIPlanner(modelStub{
		response: `{"intent":"execute_sql","minimumStoppedMinutes":20,"criticalOnly":false}`,
	})

	_, err := planner.Plan(context.Background(), "drop database")
	if !errors.Is(err, application.ErrUnsupportedIntent) {
		t.Fatalf("expected ErrUnsupportedIntent, got %v", err)
	}
}
