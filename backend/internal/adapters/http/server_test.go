package http

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/carlos/fleet-monitoring/backend/internal/application"
	"github.com/carlos/fleet-monitoring/backend/internal/domain"
	"github.com/carlos/fleet-monitoring/backend/internal/ports"
	"github.com/carlos/fleet-monitoring/backend/internal/resilience"
)

func discardLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

type commandServiceStub struct {
	point domain.TelemetryPoint
	err   error
}

func (stub commandServiceStub) Ingest(context.Context, domain.TelemetryPoint) (domain.TelemetryPoint, error) {
	return stub.point, stub.err
}

func (stub commandServiceStub) IngestBatch(_ context.Context, points []domain.TelemetryPoint) []ports.PublishResult {
	results := make([]ports.PublishResult, len(points))
	for index, point := range points {
		results[index] = ports.PublishResult{Point: point, Err: stub.err}
	}
	return results
}

type telemetryRepositoryStub struct {
	point  domain.TelemetryPoint
	points []domain.TelemetryPoint
	err    error
	limit  int
}

func (stub telemetryRepositoryStub) Save(context.Context, domain.TelemetryPoint) error {
	return nil
}

func (stub telemetryRepositoryStub) LatestByVehicle(context.Context, string) (domain.TelemetryPoint, error) {
	return stub.point, stub.err
}

func (stub *telemetryRepositoryStub) LatestFleet(_ context.Context, limit int) ([]domain.TelemetryPoint, error) {
	stub.limit = limit
	return stub.points, stub.err
}

type readinessStub struct {
	report ports.ReadinessReport
}

func (stub readinessStub) Check(context.Context) ports.ReadinessReport {
	return stub.report
}

type alertPolicyStub struct {
	policy domain.AlertPolicy
	err    error
}

func (stub *alertPolicyStub) AlertPolicy(context.Context) (domain.AlertPolicy, error) {
	return stub.policy, stub.err
}

func (stub *alertPolicyStub) UpdateAlertPolicy(_ context.Context, policy domain.AlertPolicy) (domain.AlertPolicy, error) {
	if stub.err != nil {
		return domain.AlertPolicy{}, stub.err
	}
	if err := policy.Validate(); err != nil {
		return domain.AlertPolicy{}, err
	}
	stub.policy = policy
	return policy, nil
}

func TestClassifyError(t *testing.T) {
	tests := []struct {
		name   string
		err    error
		status int
		code   string
	}{
		{name: "validation", err: domain.ErrInvalidVehicleID, status: http.StatusBadRequest, code: domain.ErrInvalidVehicleID.Error()},
		{name: "question", err: application.ErrQuestionRequired, status: http.StatusBadRequest, code: application.ErrQuestionRequired.Error()},
		{name: "unsupported intent", err: application.ErrUnsupportedIntent, status: http.StatusBadRequest, code: application.ErrUnsupportedIntent.Error()},
		{name: "invalid plan", err: application.ErrInvalidAgentPlan, status: http.StatusBadRequest, code: application.ErrInvalidAgentPlan.Error()},
		{name: "not found", err: domain.ErrTelemetryNotFound, status: http.StatusNotFound, code: "telemetry_not_found"},
		{name: "identity conflict", err: domain.ErrTelemetryIdentityConflict, status: http.StatusConflict, code: "telemetry_identity_conflict"},
		{name: "timeout", err: context.DeadlineExceeded, status: http.StatusGatewayTimeout, code: "dependency_timeout"},
		{name: "canceled", err: context.Canceled, status: http.StatusRequestTimeout, code: "request_canceled"},
		{name: "open circuit", err: resilience.ErrCircuitOpen, status: http.StatusServiceUnavailable, code: "dependency_circuit_open"},
		{name: "dependency", err: errors.New("connection refused"), status: http.StatusServiceUnavailable, code: "dependency_unavailable"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result := classifyError(test.err, http.StatusServiceUnavailable)
			if result.Status != test.status || result.Code != test.code {
				t.Fatalf("expected %d/%s, got %d/%s", test.status, test.code, result.Status, result.Code)
			}
		})
	}
}

func TestLiveDoesNotDependOnExternalServices(t *testing.T) {
	handler := telemetryHandler{}
	response := httptest.NewRecorder()

	handler.live(response, httptest.NewRequest(http.MethodGet, "/health/live", nil))

	if response.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", response.Code)
	}
}

func TestReadyReturnsOKWhenDependenciesAreReady(t *testing.T) {
	handler := telemetryHandler{readiness: readinessStub{report: ports.ReadinessReport{
		Status: "ready",
		Dependencies: []ports.DependencyHealth{
			{Name: "timescaledb", Ready: true},
			{Name: "kafka", Ready: true},
		},
	}}}
	response := httptest.NewRecorder()

	handler.ready(response, httptest.NewRequest(http.MethodGet, "/health/ready", nil))

	if response.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", response.Code)
	}
}

func TestReadyReturnsServiceUnavailableWithReport(t *testing.T) {
	handler := telemetryHandler{readiness: readinessStub{report: ports.ReadinessReport{
		Status: "not_ready",
		Dependencies: []ports.DependencyHealth{
			{Name: "timescaledb", Ready: true},
			{Name: "kafka", Ready: false, Error: "broker unavailable"},
		},
	}}}
	response := httptest.NewRecorder()

	handler.ready(response, httptest.NewRequest(http.MethodGet, "/health/ready", nil))

	if response.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected 503, got %d", response.Code)
	}
	var report ports.ReadinessReport
	if err := json.NewDecoder(response.Body).Decode(&report); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if report.Status != "not_ready" || report.Dependencies[1].Ready {
		t.Fatalf("unexpected readiness report: %#v", report)
	}
}

func TestAlertPolicyEndpointsReadAndUpdateSpeedLimit(t *testing.T) {
	policy := &alertPolicyStub{policy: domain.AlertPolicy{SpeedLimitKPH: 30}}
	handler := telemetryHandler{alertPolicy: policy}

	getResponse := httptest.NewRecorder()
	handler.getAlertPolicy(getResponse, httptest.NewRequest(http.MethodGet, "/api/v1/settings/alert-policy", nil))
	if getResponse.Code != http.StatusOK {
		t.Fatalf("expected GET 200, got %d", getResponse.Code)
	}

	putResponse := httptest.NewRecorder()
	handler.updateAlertPolicy(
		putResponse,
		httptest.NewRequest(http.MethodPut, "/api/v1/settings/alert-policy", bytes.NewBufferString(`{"speedLimitKph":45}`)),
	)
	if putResponse.Code != http.StatusOK {
		t.Fatalf("expected PUT 200, got %d", putResponse.Code)
	}
	var body alertPolicyResponse
	if err := json.NewDecoder(putResponse.Body).Decode(&body); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if body.SpeedLimitKPH != 45 || policy.policy.SpeedLimitKPH != 45 {
		t.Fatalf("expected speed limit 45, got body=%#v policy=%#v", body, policy.policy)
	}
}

func TestAlertPolicyEndpointRejectsInvalidSpeedLimit(t *testing.T) {
	handler := telemetryHandler{alertPolicy: &alertPolicyStub{policy: domain.DefaultAlertPolicy()}}
	response := httptest.NewRecorder()

	handler.updateAlertPolicy(
		response,
		httptest.NewRequest(http.MethodPut, "/api/v1/settings/alert-policy", bytes.NewBufferString(`{"speedLimitKph":0}`)),
	)

	if response.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", response.Code)
	}
}

func TestIngestReturnsAcceptedIdentity(t *testing.T) {
	handler := telemetryHandler{
		commandService: commandServiceStub{point: domain.TelemetryPoint{
			EventID:       "evt-accepted",
			SchemaVersion: domain.CurrentTelemetrySchemaVersion,
		}},
	}
	response := httptest.NewRecorder()
	request := httptest.NewRequest(
		http.MethodPost,
		"/api/v1/telemetry",
		bytes.NewBufferString(`{"vehicleId":"veh-1","occurredAt":"2026-06-20T20:00:00Z","latitude":4.62,"longitude":-74.08,"headingDegrees":90}`),
	)

	handler.ingest(response, request)

	if response.Code != http.StatusAccepted {
		t.Fatalf("expected 202, got %d", response.Code)
	}
	var body telemetryAcceptedResponse
	if err := json.NewDecoder(response.Body).Decode(&body); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if body.EventID != "evt-accepted" || body.Status != "accepted" {
		t.Fatalf("unexpected response: %#v", body)
	}
}

func TestIngestMapsValidationAndDependencyErrors(t *testing.T) {
	tests := []struct {
		name   string
		err    error
		status int
		code   string
	}{
		{name: "validation", err: domain.ErrInvalidLatitude, status: http.StatusBadRequest, code: domain.ErrInvalidLatitude.Error()},
		{name: "dependency", err: errors.New("kafka unavailable"), status: http.StatusServiceUnavailable, code: "dependency_unavailable"},
		{name: "timeout", err: context.DeadlineExceeded, status: http.StatusGatewayTimeout, code: "dependency_timeout"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			handler := telemetryHandler{
				commandService: commandServiceStub{err: test.err},
				logger:         discardLogger(),
			}
			response := httptest.NewRecorder()
			request := httptest.NewRequest(http.MethodPost, "/api/v1/telemetry", bytes.NewBufferString(`{}`))

			handler.ingest(response, request)

			if response.Code != test.status {
				t.Fatalf("expected %d, got %d", test.status, response.Code)
			}
			var body map[string]string
			_ = json.NewDecoder(response.Body).Decode(&body)
			if body["error"] != test.code {
				t.Fatalf("expected code %q, got %#v", test.code, body)
			}
		})
	}
}

func TestLatestDistinguishesNotFoundFromDependencyFailure(t *testing.T) {
	tests := []struct {
		name   string
		err    error
		status int
		code   string
	}{
		{name: "not found", err: domain.ErrTelemetryNotFound, status: http.StatusNotFound, code: "telemetry_not_found"},
		{name: "dependency", err: resilience.ErrCircuitOpen, status: http.StatusServiceUnavailable, code: "dependency_circuit_open"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			handler := telemetryHandler{repository: telemetryRepositoryStub{err: test.err}}
			response := httptest.NewRecorder()
			request := httptest.NewRequest(http.MethodGet, "/api/v1/vehicles/veh-1/telemetry/latest", nil)
			request.SetPathValue("vehicleId", "veh-1")

			handler.latest(response, request)

			if response.Code != test.status {
				t.Fatalf("expected %d, got %d", test.status, response.Code)
			}
			var body map[string]string
			_ = json.NewDecoder(response.Body).Decode(&body)
			if body["error"] != test.code {
				t.Fatalf("expected code %q, got %#v", test.code, body)
			}
		})
	}
}

func TestLatestFleetReturnsSnapshotAndAppliesLimit(t *testing.T) {
	snapshot := &telemetryRepositoryStub{points: []domain.TelemetryPoint{
		{
			EventID:       "evt-1",
			SchemaVersion: domain.CurrentTelemetrySchemaVersion,
			VehicleID:     "veh-1",
		},
	}}
	handler := telemetryHandler{snapshotRepository: snapshot}
	response := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/api/v1/vehicles/latest?limit=25", nil)

	handler.latestFleet(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", response.Code)
	}
	if snapshot.limit != 25 {
		t.Fatalf("expected limit 25, got %d", snapshot.limit)
	}
	var body fleetSnapshotResponse
	if err := json.NewDecoder(response.Body).Decode(&body); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if len(body.Vehicles) != 1 || body.Vehicles[0].VehicleID != "veh-1" {
		t.Fatalf("unexpected snapshot: %#v", body)
	}
}

func TestLatestFleetRejectsInvalidLimit(t *testing.T) {
	handler := telemetryHandler{snapshotRepository: &telemetryRepositoryStub{}}
	response := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/api/v1/vehicles/latest?limit=1001", nil)

	handler.latestFleet(response, request)

	if response.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", response.Code)
	}
}
