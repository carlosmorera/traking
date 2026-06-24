package resilient

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/carlos/fleet-monitoring/backend/internal/domain"
	"github.com/carlos/fleet-monitoring/backend/internal/ports"
)

type repositoryStub struct {
	saveErr   error
	latestErr error
}

func (repository *repositoryStub) SaveIfAbsent(context.Context, domain.TelemetryPoint) (bool, error) {
	return repository.saveErr == nil, repository.saveErr
}

func (repository *repositoryStub) PersistWithAnalytics(
	context.Context,
	domain.TelemetryPoint,
	domain.TelemetryAnalyticsEvent,
) (bool, error) {
	return repository.saveErr == nil, repository.saveErr
}

func (repository *repositoryStub) Save(context.Context, domain.TelemetryPoint) error {
	return repository.saveErr
}

func (repository *repositoryStub) LatestByVehicle(context.Context, string) (domain.TelemetryPoint, error) {
	return domain.TelemetryPoint{}, repository.latestErr
}

func (repository *repositoryStub) PreviousByVehicle(context.Context, string, time.Time) (domain.TelemetryPoint, error) {
	return domain.TelemetryPoint{}, repository.latestErr
}

func (repository *repositoryStub) LatestFleet(context.Context, int) ([]domain.TelemetryPoint, error) {
	return nil, repository.latestErr
}

func (repository *repositoryStub) StoppedVehicles(context.Context, time.Duration) ([]ports.StoppedVehicle, error) {
	return nil, repository.latestErr
}

func (repository *repositoryStub) FleetAnalyticsSummary(context.Context, int) ([]ports.FleetAnalyticsSummary, error) {
	return nil, repository.latestErr
}

func (repository *repositoryStub) SpeedingVehicles(context.Context, float64, int) ([]ports.SpeedingVehicle, error) {
	return nil, repository.latestErr
}

func (repository *repositoryStub) LowSpeedVehicles(context.Context, float64, int) ([]ports.SpeedingVehicle, error) {
	return nil, repository.latestErr
}

func (repository *repositoryStub) PendingAnalytics(context.Context, int) ([]domain.TelemetryAnalyticsEvent, error) {
	return nil, repository.latestErr
}

func (repository *repositoryStub) MarkAnalyticsPublished(context.Context, string) error {
	return repository.saveErr
}

func (repository *repositoryStub) RecordAnalyticsFailure(context.Context, string, string, time.Time) error {
	return repository.saveErr
}

func TestTelemetryRepositoryUsesIndependentReadAndWriteBreakers(t *testing.T) {
	dependencyErr := errors.New("write failed")
	inner := &repositoryStub{saveErr: dependencyErr}
	repository := NewTelemetryRepository(inner)

	for attempt := 0; attempt < 5; attempt++ {
		_, _ = repository.SaveIfAbsent(context.Background(), domain.TelemetryPoint{})
	}
	if repository.writeBreaker.State() != "open" {
		t.Fatalf("expected write breaker open, got %s", repository.writeBreaker.State())
	}
	if repository.readBreaker.State() != "closed" {
		t.Fatalf("expected read breaker closed, got %s", repository.readBreaker.State())
	}
}

func TestTelemetryRepositoryNotFoundDoesNotOpenReadBreaker(t *testing.T) {
	inner := &repositoryStub{latestErr: domain.ErrTelemetryNotFound}
	repository := NewTelemetryRepository(inner)

	for attempt := 0; attempt < 10; attempt++ {
		_, err := repository.LatestByVehicle(context.Background(), "missing")
		if !errors.Is(err, domain.ErrTelemetryNotFound) {
			t.Fatalf("expected not found, got %v", err)
		}
	}
	if repository.readBreaker.State() != "closed" {
		t.Fatalf("expected read breaker closed, got %s", repository.readBreaker.State())
	}
}

func TestTelemetryIdentityConflictDoesNotOpenWriteBreaker(t *testing.T) {
	inner := &repositoryStub{saveErr: domain.ErrTelemetryIdentityConflict}
	repository := NewTelemetryRepository(inner)

	for attempt := 0; attempt < 10; attempt++ {
		_, err := repository.PersistWithAnalytics(
			context.Background(),
			domain.TelemetryPoint{},
			domain.TelemetryAnalyticsEvent{},
		)
		if !errors.Is(err, domain.ErrTelemetryIdentityConflict) {
			t.Fatalf("expected identity conflict, got %v", err)
		}
	}
	if repository.writeBreaker.State() != "closed" {
		t.Fatalf("expected write breaker closed, got %s", repository.writeBreaker.State())
	}
}
