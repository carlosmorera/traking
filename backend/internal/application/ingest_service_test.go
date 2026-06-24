package application

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/carlos/fleet-monitoring/backend/internal/domain"
	"github.com/carlos/fleet-monitoring/backend/internal/ports"
)

type fakeCommandPublisher struct {
	published []domain.TelemetryPoint
	err       error
}

func (publisher *fakeCommandPublisher) Publish(_ context.Context, point domain.TelemetryPoint) error {
	publisher.published = append(publisher.published, point)
	return publisher.err
}

func (publisher *fakeCommandPublisher) PublishBatch(_ context.Context, points []domain.TelemetryPoint) []ports.PublishResult {
	results := make([]ports.PublishResult, len(points))
	for index, point := range points {
		publisher.published = append(publisher.published, point)
		results[index] = ports.PublishResult{Point: point, Err: publisher.err}
	}
	return results
}

type fakeIdempotentRepository struct {
	inserted  bool
	saved     []domain.TelemetryPoint
	analytics []domain.TelemetryAnalyticsEvent
}

func (repository *fakeIdempotentRepository) SaveIfAbsent(_ context.Context, point domain.TelemetryPoint) (bool, error) {
	repository.saved = append(repository.saved, point)
	return repository.inserted, nil
}

func (repository *fakeIdempotentRepository) PersistWithAnalytics(
	_ context.Context,
	point domain.TelemetryPoint,
	analytics domain.TelemetryAnalyticsEvent,
) (bool, error) {
	repository.saved = append(repository.saved, point)
	repository.analytics = append(repository.analytics, analytics)
	return repository.inserted, nil
}

type fakeRealtimePublisher struct {
	published []domain.TelemetryPoint
}

func (publisher *fakeRealtimePublisher) Publish(_ context.Context, point domain.TelemetryPoint) error {
	publisher.published = append(publisher.published, point)
	return nil
}

type fakeHistoryRepository struct {
	point domain.TelemetryPoint
	err   error
}

func (repository *fakeHistoryRepository) PreviousByVehicle(context.Context, string, time.Time) (domain.TelemetryPoint, error) {
	return repository.point, repository.err
}

type fakeAlertPublisher struct {
	alerts []domain.FleetAlert
}

func (publisher *fakeAlertPublisher) PublishAlert(_ context.Context, alert domain.FleetAlert) error {
	publisher.alerts = append(publisher.alerts, alert)
	return nil
}

func TestTelemetryCommandServicePublishesWithoutRepository(t *testing.T) {
	publisher := &fakeCommandPublisher{}
	service := NewTelemetryCommandService(publisher)
	service.now = func() time.Time {
		return time.Date(2026, time.June, 20, 20, 0, 0, 0, time.UTC)
	}

	point, err := service.Ingest(context.Background(), validTelemetry())
	if err != nil {
		t.Fatalf("Ingest returned error: %v", err)
	}
	if len(publisher.published) != 1 {
		t.Fatalf("expected one published event, got %d", len(publisher.published))
	}
	if point.EventID == "" || point.SchemaVersion != domain.CurrentTelemetrySchemaVersion {
		t.Fatalf("expected compatible identity, got %#v", point)
	}
}

func TestTelemetryCommandServiceBatchPreservesPerItemValidation(t *testing.T) {
	publisher := &fakeCommandPublisher{}
	service := NewTelemetryCommandService(publisher)
	service.now = func() time.Time {
		return time.Date(2026, time.June, 20, 20, 0, 0, 0, time.UTC)
	}
	invalid := validTelemetry()
	invalid.VehicleID = ""

	results := service.IngestBatch(context.Background(), []domain.TelemetryPoint{validTelemetry(), invalid})

	if len(results) != 2 || results[0].Err != nil || !errors.Is(results[1].Err, domain.ErrInvalidVehicleID) {
		t.Fatalf("unexpected batch results: %#v", results)
	}
	if len(publisher.published) != 1 {
		t.Fatalf("expected only valid event to be published, got %d", len(publisher.published))
	}
}

func TestTelemetryProcessorDoesNotPublishDuplicate(t *testing.T) {
	repository := &fakeIdempotentRepository{inserted: false}
	realtime := &fakeRealtimePublisher{}
	processor := NewTelemetryProcessor(
		repository,
		realtime,
		slog.New(slog.NewTextHandler(io.Discard, nil)),
	)

	inserted, err := processor.Process(context.Background(), validTelemetry())
	if err != nil {
		t.Fatalf("Process returned error: %v", err)
	}
	if inserted {
		t.Fatal("expected duplicate event not to be inserted")
	}
	if len(realtime.published) != 0 {
		t.Fatalf("expected no SSE publication for duplicate, got %d", len(realtime.published))
	}
}

func TestTelemetryProcessorPublishesAfterInsert(t *testing.T) {
	repository := &fakeIdempotentRepository{inserted: true}
	realtime := &fakeRealtimePublisher{}
	processor := NewTelemetryProcessor(
		repository,
		realtime,
		slog.New(slog.NewTextHandler(io.Discard, nil)),
	)

	inserted, err := processor.Process(context.Background(), validTelemetry())
	if err != nil {
		t.Fatalf("Process returned error: %v", err)
	}
	if !inserted || len(realtime.published) != 1 {
		t.Fatalf("expected insert and one SSE publication, inserted=%v published=%d", inserted, len(realtime.published))
	}
}

func TestTelemetryProcessorPublishesEnrichedAnalyticsAfterInsert(t *testing.T) {
	current := validTelemetry()
	current.SpeedKPH = 0
	previous := current
	previous.EventID = "evt-previous"
	previous.OccurredAt = current.OccurredAt.Add(-30 * time.Second)
	repository := &fakeIdempotentRepository{inserted: true}
	realtime := &fakeRealtimePublisher{}
	processor := NewTelemetryProcessor(
		repository,
		realtime,
		slog.New(slog.NewTextHandler(io.Discard, nil)),
	).WithAnalytics(&fakeHistoryRepository{point: previous})

	inserted, err := processor.Process(context.Background(), current)
	if err != nil {
		t.Fatalf("Process returned error: %v", err)
	}
	if !inserted || len(repository.analytics) != 1 {
		t.Fatalf("expected one analytics event, inserted=%v events=%d", inserted, len(repository.analytics))
	}
	if repository.analytics[0].StoppedSeconds != 30 {
		t.Fatalf("expected 30 stopped seconds, got %f", repository.analytics[0].StoppedSeconds)
	}
}

func TestTelemetryProcessorDoesNotPublishAnalyticsForDuplicate(t *testing.T) {
	repository := &fakeIdempotentRepository{inserted: false}
	processor := NewTelemetryProcessor(
		repository,
		&fakeRealtimePublisher{},
		slog.New(slog.NewTextHandler(io.Discard, nil)),
	).WithAnalytics(&fakeHistoryRepository{err: domain.ErrTelemetryNotFound})

	inserted, err := processor.Process(context.Background(), validTelemetry())
	if err != nil {
		t.Fatalf("Process returned error: %v", err)
	}
	if inserted || len(repository.analytics) != 1 {
		t.Fatalf("expected duplicate persistence attempt with one durable analytics payload, inserted=%v events=%d", inserted, len(repository.analytics))
	}
}

func TestTelemetryProcessorPublishesTypedAlertsAfterInsert(t *testing.T) {
	point := validTelemetry()
	point.SpeedKPH = 95
	point.IgnitionOn = false
	alerts := &fakeAlertPublisher{}
	processor := NewTelemetryProcessor(
		&fakeIdempotentRepository{inserted: true},
		&fakeRealtimePublisher{},
		slog.New(slog.NewTextHandler(io.Discard, nil)),
	).WithAlerts(alerts)

	inserted, err := processor.Process(context.Background(), point)
	if err != nil {
		t.Fatalf("Process returned error: %v", err)
	}
	if !inserted || len(alerts.alerts) != 2 {
		t.Fatalf("expected two alerts, inserted=%v alerts=%d", inserted, len(alerts.alerts))
	}
}

func TestTelemetryProcessorUsesConfiguredAlertPolicy(t *testing.T) {
	point := validTelemetry()
	point.SpeedKPH = 35
	alerts := &fakeAlertPublisher{}
	policy := NewAlertPolicyService(domain.AlertPolicy{SpeedLimitKPH: 40})
	processor := NewTelemetryProcessor(
		&fakeIdempotentRepository{inserted: true},
		&fakeRealtimePublisher{},
		slog.New(slog.NewTextHandler(io.Discard, nil)),
	).WithAlerts(alerts).WithAlertPolicy(policy)

	inserted, err := processor.Process(context.Background(), point)
	if err != nil {
		t.Fatalf("Process returned error: %v", err)
	}
	if !inserted || len(alerts.alerts) != 0 {
		t.Fatalf("expected no alert with speed limit 40, inserted=%v alerts=%d", inserted, len(alerts.alerts))
	}

	if _, err := policy.UpdateAlertPolicy(context.Background(), domain.AlertPolicy{SpeedLimitKPH: 30}); err != nil {
		t.Fatalf("UpdateAlertPolicy returned error: %v", err)
	}
	point.EventID = "evt-2"
	inserted, err = processor.Process(context.Background(), point)
	if err != nil {
		t.Fatalf("Process returned error after policy update: %v", err)
	}
	if !inserted || len(alerts.alerts) != 1 || alerts.alerts[0].Type != domain.AlertTypeSpeeding {
		t.Fatalf("expected speeding alert with speed limit 30, inserted=%v alerts=%#v", inserted, alerts.alerts)
	}
}

func TestTelemetryProcessorDoesNotPublishAlertsForDuplicate(t *testing.T) {
	alerts := &fakeAlertPublisher{}
	processor := NewTelemetryProcessor(
		&fakeIdempotentRepository{inserted: false},
		&fakeRealtimePublisher{},
		slog.New(slog.NewTextHandler(io.Discard, nil)),
	).WithAlerts(alerts)

	inserted, err := processor.Process(context.Background(), validTelemetry())
	if err != nil {
		t.Fatalf("Process returned error: %v", err)
	}
	if inserted || len(alerts.alerts) != 0 {
		t.Fatalf("expected no duplicate alerts, inserted=%v alerts=%d", inserted, len(alerts.alerts))
	}
}

func validTelemetry() domain.TelemetryPoint {
	return domain.TelemetryPoint{
		EventID:        "evt-1",
		SchemaVersion:  domain.CurrentTelemetrySchemaVersion,
		VehicleID:      "veh-1",
		OccurredAt:     time.Date(2026, time.June, 20, 19, 59, 0, 0, time.UTC),
		Latitude:       4.62,
		Longitude:      -74.08,
		SpeedKPH:       20,
		HeadingDegrees: 90,
		IgnitionOn:     true,
		Source:         "test",
	}
}
