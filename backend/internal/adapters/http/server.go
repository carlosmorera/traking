package http

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/carlos/fleet-monitoring/backend/internal/application"
	"github.com/carlos/fleet-monitoring/backend/internal/domain"
	"github.com/carlos/fleet-monitoring/backend/internal/ports"
	"github.com/carlos/fleet-monitoring/backend/internal/resilience"
)

func RegisterRoutes(
	mux *http.ServeMux,
	commandService ports.TelemetryIngestUseCase,
	repository ports.TelemetryRepository,
	snapshotRepository ports.FleetSnapshotRepository,
	agent ports.OperationalAgent,
	alertPolicy ports.AlertPolicyUseCase,
	readiness ports.ReadinessUseCase,
	hub *TelemetryHub,
	logger *slog.Logger,
) {
	handler := telemetryHandler{
		commandService:     commandService,
		repository:         repository,
		snapshotRepository: snapshotRepository,
		agent:              agent,
		alertPolicy:        alertPolicy,
		readiness:          readiness,
		hub:                hub,
		logger:             logger,
	}
	mux.HandleFunc("GET /healthz", handler.live)
	mux.HandleFunc("GET /health/live", handler.live)
	mux.HandleFunc("GET /health/ready", handler.ready)
	mux.HandleFunc("POST /api/v1/telemetry", handler.ingest)
	mux.HandleFunc("POST /api/v1/telemetry/bulk", handler.ingestBulk)
	mux.HandleFunc("GET /api/v1/vehicles/{vehicleId}/telemetry/latest", handler.latest)
	mux.HandleFunc("GET /api/v1/vehicles/latest", handler.latestFleet)
	mux.HandleFunc("POST /api/v1/assistant/query", handler.askAssistant)
	mux.HandleFunc("GET /api/v1/settings/alert-policy", handler.getAlertPolicy)
	mux.HandleFunc("PUT /api/v1/settings/alert-policy", handler.updateAlertPolicy)
	mux.Handle("GET /api/v1/telemetry/stream", hub)
}

type telemetryHandler struct {
	commandService     ports.TelemetryIngestUseCase
	repository         ports.TelemetryRepository
	snapshotRepository ports.FleetSnapshotRepository
	agent              ports.OperationalAgent
	alertPolicy        ports.AlertPolicyUseCase
	readiness          ports.ReadinessUseCase
	hub                *TelemetryHub
	logger             *slog.Logger
}

func (handler telemetryHandler) live(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "alive"})
}

func (handler telemetryHandler) ready(w http.ResponseWriter, r *http.Request) {
	report := handler.readiness.Check(r.Context())
	status := http.StatusOK
	if report.Status != "ready" {
		status = http.StatusServiceUnavailable
	}
	writeJSON(w, status, report)
}

func (handler telemetryHandler) ingest(w http.ResponseWriter, r *http.Request) {
	var request telemetryRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json")
		return
	}
	point, err := handler.commandService.Ingest(r.Context(), request.toDomain())
	if err != nil {
		handler.logger.Warn("telemetry ingest failed", "error", err)
		writeAPIError(w, classifyError(err, http.StatusServiceUnavailable))
		return
	}
	writeJSON(w, http.StatusAccepted, telemetryAcceptedResponse{
		EventID:       point.EventID,
		SchemaVersion: point.SchemaVersion,
		Status:        "accepted",
	})
}

func (handler telemetryHandler) ingestBulk(w http.ResponseWriter, r *http.Request) {
	var request telemetryBulkRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json")
		return
	}
	if len(request.Telemetry) == 0 || len(request.Telemetry) > 1000 {
		writeError(w, http.StatusBadRequest, "invalid_batch_size")
		return
	}
	points := make([]domain.TelemetryPoint, len(request.Telemetry))
	for index, point := range request.Telemetry {
		points[index] = point.toDomain()
	}
	published := handler.commandService.IngestBatch(r.Context(), points)
	response := telemetryBulkResponse{Results: make([]telemetryBulkResult, len(published))}
	for index, result := range published {
		response.Results[index] = telemetryBulkResult{
			EventID:       result.Point.EventID,
			SchemaVersion: result.Point.SchemaVersion,
			Status:        "accepted",
		}
		if result.Err != nil {
			classified := classifyError(result.Err, http.StatusServiceUnavailable)
			response.Results[index].Status = "rejected"
			response.Results[index].Error = classified.Code
			handler.logger.Warn("telemetry bulk publish failed",
				"event_id", result.Point.EventID,
				"vehicle_id", result.Point.VehicleID,
				"error", result.Err,
			)
		}
	}
	writeJSON(w, http.StatusAccepted, response)
}

func (handler telemetryHandler) askAssistant(w http.ResponseWriter, r *http.Request) {
	var request assistantRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json")
		return
	}
	answer, err := handler.agent.Ask(r.Context(), request.Question)
	if err != nil {
		writeAPIError(w, classifyError(err, http.StatusServiceUnavailable))
		return
	}
	writeJSON(w, http.StatusOK, answer)
}

func (handler telemetryHandler) getAlertPolicy(w http.ResponseWriter, r *http.Request) {
	if handler.alertPolicy == nil {
		writeError(w, http.StatusServiceUnavailable, "alert_policy_unavailable")
		return
	}
	policy, err := handler.alertPolicy.AlertPolicy(r.Context())
	if err != nil {
		writeAPIError(w, classifyError(err, http.StatusServiceUnavailable))
		return
	}
	writeJSON(w, http.StatusOK, alertPolicyResponse{SpeedLimitKPH: policy.SpeedLimitKPH})
}

func (handler telemetryHandler) updateAlertPolicy(w http.ResponseWriter, r *http.Request) {
	if handler.alertPolicy == nil {
		writeError(w, http.StatusServiceUnavailable, "alert_policy_unavailable")
		return
	}
	var request alertPolicyRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json")
		return
	}
	policy, err := handler.alertPolicy.UpdateAlertPolicy(r.Context(), domain.AlertPolicy{
		SpeedLimitKPH: request.SpeedLimitKPH,
	})
	if err != nil {
		writeAPIError(w, classifyError(err, http.StatusBadRequest))
		return
	}
	writeJSON(w, http.StatusOK, alertPolicyResponse{SpeedLimitKPH: policy.SpeedLimitKPH})
}

func (handler telemetryHandler) latest(w http.ResponseWriter, r *http.Request) {
	vehicleID := strings.TrimSpace(r.PathValue("vehicleId"))
	if vehicleID == "" {
		writeError(w, http.StatusBadRequest, domain.ErrInvalidVehicleID.Error())
		return
	}
	point, err := handler.repository.LatestByVehicle(r.Context(), vehicleID)
	if err != nil {
		writeAPIError(w, classifyError(err, http.StatusServiceUnavailable))
		return
	}
	writeJSON(w, http.StatusOK, telemetryFromDomain(point))
}

func (handler telemetryHandler) latestFleet(w http.ResponseWriter, r *http.Request) {
	limit := 500
	if rawLimit := strings.TrimSpace(r.URL.Query().Get("limit")); rawLimit != "" {
		parsed, err := strconv.Atoi(rawLimit)
		if err != nil || parsed < 1 || parsed > 1000 {
			writeError(w, http.StatusBadRequest, "invalid_limit")
			return
		}
		limit = parsed
	}

	points, err := handler.snapshotRepository.LatestFleet(r.Context(), limit)
	if err != nil {
		writeAPIError(w, classifyError(err, http.StatusServiceUnavailable))
		return
	}
	vehicles := make([]telemetryResponse, len(points))
	for index, point := range points {
		vehicles[index] = telemetryFromDomain(point)
	}
	writeJSON(w, http.StatusOK, fleetSnapshotResponse{Vehicles: vehicles})
}

type apiError struct {
	Status int
	Code   string
}

func classifyError(err error, fallbackStatus int) apiError {
	switch {
	case isValidationError(err),
		errors.Is(err, application.ErrQuestionRequired),
		errors.Is(err, application.ErrUnsupportedIntent),
		errors.Is(err, application.ErrInvalidAgentPlan):
		return apiError{Status: http.StatusBadRequest, Code: err.Error()}
	case errors.Is(err, domain.ErrTelemetryNotFound):
		return apiError{Status: http.StatusNotFound, Code: "telemetry_not_found"}
	case errors.Is(err, domain.ErrTelemetryIdentityConflict):
		return apiError{Status: http.StatusConflict, Code: "telemetry_identity_conflict"}
	case errors.Is(err, context.DeadlineExceeded):
		return apiError{Status: http.StatusGatewayTimeout, Code: "dependency_timeout"}
	case errors.Is(err, context.Canceled):
		return apiError{Status: http.StatusRequestTimeout, Code: "request_canceled"}
	case errors.Is(err, resilience.ErrCircuitOpen):
		return apiError{Status: http.StatusServiceUnavailable, Code: "dependency_circuit_open"}
	default:
		return apiError{Status: fallbackStatus, Code: "dependency_unavailable"}
	}
}

func isValidationError(err error) bool {
	return errors.Is(err, domain.ErrInvalidEventID) ||
		errors.Is(err, domain.ErrInvalidSchema) ||
		errors.Is(err, domain.ErrInvalidVehicleID) ||
		errors.Is(err, domain.ErrInvalidLatitude) ||
		errors.Is(err, domain.ErrInvalidLongitude) ||
		errors.Is(err, domain.ErrInvalidSpeed) ||
		errors.Is(err, domain.ErrInvalidHeading) ||
		errors.Is(err, domain.ErrInvalidTimestamp)
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeError(w http.ResponseWriter, status int, code string) {
	writeJSON(w, status, map[string]string{"error": code})
}

func writeAPIError(w http.ResponseWriter, err apiError) {
	writeError(w, err.Status, err.Code)
}
