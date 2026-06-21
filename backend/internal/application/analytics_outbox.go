package application

import (
	"context"
	"log/slog"
	"time"

	"github.com/carlos/fleet-monitoring/backend/internal/ports"
)

type AnalyticsOutboxDispatcher struct {
	outbox    ports.TelemetryAnalyticsOutbox
	publisher ports.TelemetryAnalyticsPublisher
	logger    *slog.Logger
	interval  time.Duration
	now       func() time.Time
}

func NewAnalyticsOutboxDispatcher(
	outbox ports.TelemetryAnalyticsOutbox,
	publisher ports.TelemetryAnalyticsPublisher,
	logger *slog.Logger,
) *AnalyticsOutboxDispatcher {
	return &AnalyticsOutboxDispatcher{
		outbox:    outbox,
		publisher: publisher,
		logger:    logger,
		interval:  time.Second,
		now:       time.Now,
	}
}

// Run continuously drains durable analytics records. Failed publications stay
// in the outbox with a retry delay so Kafka outages do not lose data or block
// raw telemetry consumption.
func (dispatcher *AnalyticsOutboxDispatcher) Run(ctx context.Context) error {
	ticker := time.NewTicker(dispatcher.interval)
	defer ticker.Stop()

	for {
		if err := dispatcher.DispatchOnce(ctx); err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			dispatcher.logger.Error("analytics outbox dispatch failed", "error", err)
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
		}
	}
}

func (dispatcher *AnalyticsOutboxDispatcher) DispatchOnce(ctx context.Context) error {
	events, err := dispatcher.outbox.PendingAnalytics(ctx, 100)
	if err != nil {
		return err
	}
	for _, event := range events {
		if err := dispatcher.publisher.PublishAnalytics(ctx, event); err != nil {
			retryAt := dispatcher.now().UTC().Add(2 * time.Second)
			if recordErr := dispatcher.outbox.RecordAnalyticsFailure(
				ctx,
				event.EventID,
				err.Error(),
				retryAt,
			); recordErr != nil {
				return recordErr
			}
			dispatcher.logger.Warn("analytics outbox publish failed",
				"event_id", event.EventID,
				"error", err,
			)
			continue
		}
		if err := dispatcher.outbox.MarkAnalyticsPublished(ctx, event.EventID); err != nil {
			return err
		}
	}
	return nil
}
