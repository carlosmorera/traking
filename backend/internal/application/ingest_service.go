package application

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/carlos/fleet-monitoring/backend/internal/domain"
	"github.com/carlos/fleet-monitoring/backend/internal/ports"
)

type TelemetryCommandService struct {
	publisher ports.TelemetryCommandPublisher
	now       func() time.Time
}

func NewTelemetryCommandService(publisher ports.TelemetryCommandPublisher) *TelemetryCommandService {
	return &TelemetryCommandService{publisher: publisher, now: time.Now}
}

// Ingest validates and publishes telemetry to the asynchronous command stream.
// It deliberately performs no database work, keeping HTTP latency independent
// from TimescaleDB and making Kafka the ingestion system of record.
func (service *TelemetryCommandService) Ingest(ctx context.Context, point domain.TelemetryPoint) (domain.TelemetryPoint, error) {
	point = service.prepare(point)
	if err := point.Validate(service.now().UTC()); err != nil {
		return domain.TelemetryPoint{}, err
	}
	if err := service.publisher.Publish(ctx, point); err != nil {
		return domain.TelemetryPoint{}, err
	}
	return point, nil
}

func (service *TelemetryCommandService) IngestBatch(ctx context.Context, points []domain.TelemetryPoint) []ports.PublishResult {
	results := make([]ports.PublishResult, len(points))
	validPoints := make([]domain.TelemetryPoint, 0, len(points))
	validIndexes := make([]int, 0, len(points))
	now := service.now().UTC()

	for index, point := range points {
		point = service.prepare(point)
		results[index].Point = point
		if err := point.Validate(now); err != nil {
			results[index].Err = err
			continue
		}
		validPoints = append(validPoints, point)
		validIndexes = append(validIndexes, index)
	}

	if len(validPoints) == 0 {
		return results
	}
	published := service.publisher.PublishBatch(ctx, validPoints)
	for index, resultIndex := range validIndexes {
		if index >= len(published) {
			results[resultIndex].Err = context.Canceled
			continue
		}
		results[resultIndex] = published[index]
	}
	return results
}

func (service *TelemetryCommandService) prepare(point domain.TelemetryPoint) domain.TelemetryPoint {
	point = point.WithCompatibleIdentity()
	if point.ReceivedAt.IsZero() {
		point.ReceivedAt = service.now().UTC()
	}
	if point.Source == "" {
		point.Source = "unknown"
	}
	if point.Metadata == nil {
		point.Metadata = map[string]string{}
	}
	return point
}

type TelemetryProcessor struct {
	repository        ports.TelemetryProcessingRepository
	publisher         ports.TelemetryPublisher
	historyRepository ports.TelemetryHistoryRepository
	alertPublisher    ports.FleetAlertPublisher
	alertPolicy       ports.AlertPolicyReader
	logger            *slog.Logger
	now               func() time.Time
}

func (service *TelemetryProcessor) WithAlerts(publisher ports.FleetAlertPublisher) *TelemetryProcessor {
	service.alertPublisher = publisher
	return service
}

func (service *TelemetryProcessor) WithAlertPolicy(reader ports.AlertPolicyReader) *TelemetryProcessor {
	service.alertPolicy = reader
	return service
}

func NewTelemetryProcessor(
	repository ports.TelemetryProcessingRepository,
	publisher ports.TelemetryPublisher,
	logger *slog.Logger,
) *TelemetryProcessor {
	return &TelemetryProcessor{
		repository: repository,
		publisher:  publisher,
		logger:     logger,
		now:        time.Now,
	}
}

func (service *TelemetryProcessor) WithAnalytics(
	historyRepository ports.TelemetryHistoryRepository,
) *TelemetryProcessor {
	service.historyRepository = historyRepository
	return service
}

// Process persists a consumed event once and publishes it to real-time clients
// only after the transaction commits. Duplicate deliveries are acknowledged
// without producing duplicate SSE notifications.
func (service *TelemetryProcessor) Process(ctx context.Context, point domain.TelemetryPoint) (bool, error) {
	point = point.WithCompatibleIdentity()
	if point.ReceivedAt.IsZero() {
		point.ReceivedAt = service.now().UTC()
	}
	if point.Source == "" {
		point.Source = "unknown"
	}
	if point.Metadata == nil {
		point.Metadata = map[string]string{}
	}
	if err := point.Validate(service.now().UTC()); err != nil {
		return false, err
	}

	var previous *domain.TelemetryPoint
	if service.historyRepository != nil {
		historyPoint, historyErr := service.historyRepository.PreviousByVehicle(ctx, point.VehicleID, point.OccurredAt)
		if historyErr != nil && !errors.Is(historyErr, domain.ErrTelemetryNotFound) {
			return false, historyErr
		}
		if historyErr == nil {
			previous = &historyPoint
		}
	}

	analytics := domain.BuildTelemetryAnalytics(point, previous)
	inserted, err := service.repository.PersistWithAnalytics(ctx, point, analytics)
	if err != nil || !inserted {
		return inserted, err
	}
	if err := service.publisher.Publish(ctx, point); err != nil {
		service.logger.Warn("telemetry SSE publish failed", "event_id", point.EventID, "error", err)
	}
	if service.alertPublisher != nil {
		policy := domain.DefaultAlertPolicy()
		if service.alertPolicy != nil {
			currentPolicy, policyErr := service.alertPolicy.AlertPolicy(ctx)
			if policyErr != nil {
				service.logger.Warn("alert policy read failed", "error", policyErr)
			} else {
				policy = currentPolicy
			}
		}
		for _, alert := range domain.BuildFleetAlertsWithPolicy(point, policy) {
			if err := service.alertPublisher.PublishAlert(ctx, alert); err != nil {
				service.logger.Warn("fleet alert publish failed",
					"alert_id", alert.ID,
					"vehicle_id", point.VehicleID,
					"error", err,
				)
			}
		}
	}
	return true, nil
}
