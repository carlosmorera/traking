package kafka

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"math/rand/v2"
	"time"

	"github.com/carlos/fleet-monitoring/backend/internal/domain"
	"github.com/carlos/fleet-monitoring/backend/internal/ports"
	"github.com/segmentio/kafka-go"
)

type ConsumerConfig struct {
	Brokers []string
	Topic   string
	GroupID string
}

type TelemetryConsumer struct {
	reader              *kafka.Reader
	processor           ports.TelemetryProcessUseCase
	deadLetterPublisher ports.DeadLetterPublisher
	logger              *slog.Logger
}

func NewTelemetryConsumer(
	config ConsumerConfig,
	processor ports.TelemetryProcessUseCase,
	deadLetterPublisher ports.DeadLetterPublisher,
	logger *slog.Logger,
) *TelemetryConsumer {
	return &TelemetryConsumer{
		reader: kafka.NewReader(kafka.ReaderConfig{
			Brokers:        config.Brokers,
			Topic:          config.Topic,
			GroupID:        config.GroupID,
			CommitInterval: time.Second,
			MinBytes:       1,
			MaxBytes:       10e6,
		}),
		processor:           processor,
		deadLetterPublisher: deadLetterPublisher,
		logger:              logger,
	}
}

// Run consumes telemetry asynchronously from Kafka and commits offsets only after
// the application use case has accepted the event, preserving at-least-once
// delivery when TimescaleDB or downstream processing is temporarily saturated.
func (consumer *TelemetryConsumer) Run(ctx context.Context) error {
	defer consumer.reader.Close()
	for {
		message, err := consumer.reader.FetchMessage(ctx)
		if err != nil {
			return err
		}
		var event telemetryEvent
		if err := json.Unmarshal(message.Value, &event); err != nil {
			if err := consumer.deadLetter(ctx, message, err); err != nil {
				return err
			}
			if err := consumer.reader.CommitMessages(ctx, message); err != nil {
				return err
			}
			continue
		}

		if err := consumer.processWithRetry(ctx, event.ToDomain()); err != nil {
			if err := consumer.deadLetter(ctx, message, err); err != nil {
				return err
			}
			if err := consumer.reader.CommitMessages(ctx, message); err != nil {
				return err
			}
			continue
		}
		if err := consumer.reader.CommitMessages(ctx, message); err != nil {
			return err
		}
	}
}

func (consumer *TelemetryConsumer) processWithRetry(ctx context.Context, point domain.TelemetryPoint) error {
	var lastErr error
	for attempt := 0; attempt < 3; attempt++ {
		_, lastErr = consumer.processor.Process(ctx, point)
		if lastErr == nil {
			return nil
		}
		if isPermanent(lastErr) {
			return lastErr
		}
		delay := 100*time.Millisecond*(1<<attempt) + time.Duration(rand.IntN(75))*time.Millisecond
		timer := time.NewTimer(delay)
		select {
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		case <-timer.C:
		}
	}
	return lastErr
}

func (consumer *TelemetryConsumer) deadLetter(ctx context.Context, message kafka.Message, cause error) error {
	consumer.logger.Warn("telemetry moved to dead letter",
		"topic", message.Topic,
		"partition", message.Partition,
		"offset", message.Offset,
		"error", cause,
	)
	return consumer.deadLetterPublisher.PublishDeadLetter(ctx, ports.DeadLetter{
		SourceTopic:     message.Topic,
		SourcePartition: message.Partition,
		SourceOffset:    message.Offset,
		Key:             message.Key,
		Payload:         message.Value,
		Cause:           cause.Error(),
		FailedAt:        time.Now().UTC(),
	})
}

func isPermanent(err error) bool {
	return errors.Is(err, domain.ErrInvalidEventID) ||
		errors.Is(err, domain.ErrInvalidSchema) ||
		errors.Is(err, domain.ErrInvalidVehicleID) ||
		errors.Is(err, domain.ErrInvalidLatitude) ||
		errors.Is(err, domain.ErrInvalidLongitude) ||
		errors.Is(err, domain.ErrInvalidSpeed) ||
		errors.Is(err, domain.ErrInvalidHeading) ||
		errors.Is(err, domain.ErrInvalidTimestamp)
}
