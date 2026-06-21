package application

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/carlos/fleet-monitoring/backend/internal/domain"
)

type outboxStub struct {
	events       []domain.TelemetryAnalyticsEvent
	published    []string
	failed       []string
	pendingError error
}

func (stub *outboxStub) PendingAnalytics(context.Context, int) ([]domain.TelemetryAnalyticsEvent, error) {
	return stub.events, stub.pendingError
}

func (stub *outboxStub) MarkAnalyticsPublished(_ context.Context, eventID string) error {
	stub.published = append(stub.published, eventID)
	return nil
}

func (stub *outboxStub) RecordAnalyticsFailure(_ context.Context, eventID, _ string, _ time.Time) error {
	stub.failed = append(stub.failed, eventID)
	return nil
}

type analyticsPublisherStub struct {
	err error
}

func (stub analyticsPublisherStub) PublishAnalytics(context.Context, domain.TelemetryAnalyticsEvent) error {
	return stub.err
}

func TestAnalyticsOutboxDispatcherMarksSuccessfulPublication(t *testing.T) {
	outbox := &outboxStub{events: []domain.TelemetryAnalyticsEvent{{EventID: "evt-1"}}}
	dispatcher := NewAnalyticsOutboxDispatcher(
		outbox,
		analyticsPublisherStub{},
		slog.New(slog.NewTextHandler(io.Discard, nil)),
	)

	if err := dispatcher.DispatchOnce(context.Background()); err != nil {
		t.Fatalf("DispatchOnce: %v", err)
	}
	if len(outbox.published) != 1 || len(outbox.failed) != 0 {
		t.Fatalf("unexpected outbox state: %#v", outbox)
	}
}

func TestAnalyticsOutboxDispatcherKeepsFailedPublicationForRetry(t *testing.T) {
	outbox := &outboxStub{events: []domain.TelemetryAnalyticsEvent{{EventID: "evt-1"}}}
	dispatcher := NewAnalyticsOutboxDispatcher(
		outbox,
		analyticsPublisherStub{err: errors.New("kafka unavailable")},
		slog.New(slog.NewTextHandler(io.Discard, nil)),
	)

	if err := dispatcher.DispatchOnce(context.Background()); err != nil {
		t.Fatalf("DispatchOnce: %v", err)
	}
	if len(outbox.published) != 0 || len(outbox.failed) != 1 {
		t.Fatalf("unexpected outbox state: %#v", outbox)
	}
}
