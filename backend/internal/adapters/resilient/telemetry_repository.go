package resilient

import (
	"context"
	"errors"
	"time"

	"github.com/carlos/fleet-monitoring/backend/internal/domain"
	"github.com/carlos/fleet-monitoring/backend/internal/ports"
	"github.com/carlos/fleet-monitoring/backend/internal/resilience"
)

type TelemetryRepository struct {
	inner interface {
		ports.TelemetryRepository
		ports.IdempotentTelemetryRepository
		ports.TelemetryProcessingRepository
		ports.TelemetryHistoryRepository
		ports.FleetSnapshotRepository
		ports.TelemetryAnalyticsOutbox
	}
	writeBreaker *resilience.CircuitBreaker
	readBreaker  *resilience.CircuitBreaker
}

func NewTelemetryRepository(inner interface {
	ports.TelemetryRepository
	ports.IdempotentTelemetryRepository
	ports.TelemetryProcessingRepository
	ports.TelemetryHistoryRepository
	ports.FleetSnapshotRepository
	ports.TelemetryAnalyticsOutbox
}) *TelemetryRepository {
	return &TelemetryRepository{
		inner:        inner,
		writeBreaker: resilience.NewCircuitBreaker(5, 8*time.Second),
		readBreaker:  resilience.NewCircuitBreaker(5, 8*time.Second),
	}
}

func (repository *TelemetryRepository) PersistWithAnalytics(
	ctx context.Context,
	point domain.TelemetryPoint,
	analytics domain.TelemetryAnalyticsEvent,
) (bool, error) {
	var inserted bool
	err := repository.writeBreaker.Execute(ctx, func(operationCtx context.Context) error {
		var err error
		inserted, err = repository.inner.PersistWithAnalytics(operationCtx, point, analytics)
		return err
	})
	return inserted, err
}

func (repository *TelemetryRepository) PendingAnalytics(
	ctx context.Context,
	limit int,
) ([]domain.TelemetryAnalyticsEvent, error) {
	var events []domain.TelemetryAnalyticsEvent
	err := repository.readBreaker.Execute(ctx, func(operationCtx context.Context) error {
		var err error
		events, err = repository.inner.PendingAnalytics(operationCtx, limit)
		return err
	})
	return events, err
}

func (repository *TelemetryRepository) MarkAnalyticsPublished(ctx context.Context, eventID string) error {
	return repository.writeBreaker.Execute(ctx, func(operationCtx context.Context) error {
		return repository.inner.MarkAnalyticsPublished(operationCtx, eventID)
	})
}

func (repository *TelemetryRepository) RecordAnalyticsFailure(
	ctx context.Context,
	eventID string,
	cause string,
	retryAt time.Time,
) error {
	return repository.writeBreaker.Execute(ctx, func(operationCtx context.Context) error {
		return repository.inner.RecordAnalyticsFailure(operationCtx, eventID, cause, retryAt)
	})
}

func (repository *TelemetryRepository) LatestFleet(ctx context.Context, limit int) ([]domain.TelemetryPoint, error) {
	var points []domain.TelemetryPoint
	err := repository.readBreaker.Execute(ctx, func(operationCtx context.Context) error {
		var err error
		points, err = repository.inner.LatestFleet(operationCtx, limit)
		return err
	})
	return points, err
}

func (repository *TelemetryRepository) PreviousByVehicle(ctx context.Context, vehicleID string, before time.Time) (domain.TelemetryPoint, error) {
	var point domain.TelemetryPoint
	var operationErr error
	err := repository.readBreaker.Execute(ctx, func(operationCtx context.Context) error {
		point, operationErr = repository.inner.PreviousByVehicle(operationCtx, vehicleID, before)
		if errors.Is(operationErr, domain.ErrTelemetryNotFound) {
			return nil
		}
		return operationErr
	})
	if err == nil && operationErr != nil {
		return domain.TelemetryPoint{}, operationErr
	}
	return point, err
}

func (repository *TelemetryRepository) SaveIfAbsent(ctx context.Context, point domain.TelemetryPoint) (bool, error) {
	var inserted bool
	err := repository.writeBreaker.Execute(ctx, func(operationCtx context.Context) error {
		var err error
		inserted, err = repository.inner.SaveIfAbsent(operationCtx, point)
		return err
	})
	return inserted, err
}

func (repository *TelemetryRepository) Save(ctx context.Context, point domain.TelemetryPoint) error {
	return repository.writeBreaker.Execute(ctx, func(operationCtx context.Context) error {
		return repository.inner.Save(operationCtx, point)
	})
}

func (repository *TelemetryRepository) LatestByVehicle(ctx context.Context, vehicleID string) (domain.TelemetryPoint, error) {
	var point domain.TelemetryPoint
	var operationErr error
	err := repository.readBreaker.Execute(ctx, func(operationCtx context.Context) error {
		point, operationErr = repository.inner.LatestByVehicle(operationCtx, vehicleID)
		if errors.Is(operationErr, domain.ErrTelemetryNotFound) {
			return nil
		}
		return operationErr
	})
	if err == nil && operationErr != nil {
		return domain.TelemetryPoint{}, operationErr
	}
	return point, err
}
