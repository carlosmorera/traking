package kafka

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/carlos/fleet-monitoring/backend/internal/domain"
	"github.com/carlos/fleet-monitoring/backend/internal/ports"
	segmentio "github.com/segmentio/kafka-go"
)

type ProducerConfig struct {
	Brokers         []string
	TelemetryTopic  string
	DeadLetterTopic string
	AnalyticsTopic  string
}

type TelemetryProducer struct {
	telemetryWriter  *segmentio.Writer
	deadLetterWriter *segmentio.Writer
	analyticsWriter  *segmentio.Writer
	brokers          []string
	telemetryTopic   string
}

func NewTelemetryProducer(config ProducerConfig) *TelemetryProducer {
	return &TelemetryProducer{
		telemetryWriter: &segmentio.Writer{
			Addr:                   segmentio.TCP(config.Brokers...),
			Topic:                  config.TelemetryTopic,
			Balancer:               &segmentio.Hash{},
			RequiredAcks:           segmentio.RequireAll,
			BatchTimeout:           10 * time.Millisecond,
			WriteTimeout:           5 * time.Second,
			AllowAutoTopicCreation: true,
		},
		deadLetterWriter: &segmentio.Writer{
			Addr:                   segmentio.TCP(config.Brokers...),
			Topic:                  config.DeadLetterTopic,
			Balancer:               &segmentio.Hash{},
			RequiredAcks:           segmentio.RequireAll,
			WriteTimeout:           5 * time.Second,
			AllowAutoTopicCreation: true,
		},
		analyticsWriter: &segmentio.Writer{
			Addr:                   segmentio.TCP(config.Brokers...),
			Topic:                  config.AnalyticsTopic,
			Balancer:               &segmentio.Hash{},
			RequiredAcks:           segmentio.RequireAll,
			BatchTimeout:           10 * time.Millisecond,
			WriteTimeout:           5 * time.Second,
			AllowAutoTopicCreation: true,
		},
		brokers:        append([]string(nil), config.Brokers...),
		telemetryTopic: config.TelemetryTopic,
	}
}

func (producer *TelemetryProducer) Name() string {
	return "kafka"
}

func (producer *TelemetryProducer) Check(ctx context.Context) error {
	if len(producer.brokers) == 0 {
		return errors.New("kafka brokers are not configured")
	}

	var lastErr error
	dialer := &segmentio.Dialer{}
	for _, broker := range producer.brokers {
		connection, err := dialer.DialContext(ctx, "tcp", broker)
		if err != nil {
			lastErr = err
			continue
		}
		if deadline, ok := ctx.Deadline(); ok {
			_ = connection.SetDeadline(deadline)
		}
		_, readErr := connection.ReadPartitions(producer.telemetryTopic)
		closeErr := connection.Close()
		if readErr == nil && closeErr == nil {
			return nil
		}
		if readErr != nil {
			lastErr = readErr
		} else {
			lastErr = closeErr
		}
	}
	if lastErr == nil {
		lastErr = errors.New("kafka is unavailable")
	}
	return fmt.Errorf("kafka readiness check failed: %w", lastErr)
}

func (producer *TelemetryProducer) Close() error {
	telemetryErr := producer.telemetryWriter.Close()
	deadLetterErr := producer.deadLetterWriter.Close()
	analyticsErr := producer.analyticsWriter.Close()
	if telemetryErr != nil {
		return telemetryErr
	}
	if deadLetterErr != nil {
		return deadLetterErr
	}
	return analyticsErr
}

func (producer *TelemetryProducer) Publish(ctx context.Context, point domain.TelemetryPoint) error {
	message, err := telemetryMessage(point)
	if err != nil {
		return err
	}
	return producer.telemetryWriter.WriteMessages(ctx, message)
}

func (producer *TelemetryProducer) PublishBatch(ctx context.Context, points []domain.TelemetryPoint) []ports.PublishResult {
	results := make([]ports.PublishResult, len(points))
	messages := make([]segmentio.Message, 0, len(points))
	messageIndexes := make([]int, 0, len(points))
	for index, point := range points {
		results[index].Point = point
		message, err := telemetryMessage(point)
		if err != nil {
			results[index].Err = err
			continue
		}
		messages = append(messages, message)
		messageIndexes = append(messageIndexes, index)
	}
	if len(messages) == 0 {
		return results
	}

	if err := producer.telemetryWriter.WriteMessages(ctx, messages...); err != nil {
		if writeErrors, ok := err.(segmentio.WriteErrors); ok {
			for messageIndex, index := range messageIndexes {
				if messageIndex < len(writeErrors) {
					results[index].Err = writeErrors[messageIndex]
				}
			}
			return results
		}
		for _, index := range messageIndexes {
			results[index].Err = err
		}
	}
	return results
}

func (producer *TelemetryProducer) PublishDeadLetter(ctx context.Context, deadLetter ports.DeadLetter) error {
	payload, err := json.Marshal(struct {
		SourceTopic     string    `json:"sourceTopic"`
		SourcePartition int       `json:"sourcePartition"`
		SourceOffset    int64     `json:"sourceOffset"`
		Cause           string    `json:"cause"`
		FailedAt        time.Time `json:"failedAt"`
		Payload         []byte    `json:"payload"`
	}{
		SourceTopic:     deadLetter.SourceTopic,
		SourcePartition: deadLetter.SourcePartition,
		SourceOffset:    deadLetter.SourceOffset,
		Cause:           deadLetter.Cause,
		FailedAt:        deadLetter.FailedAt,
		Payload:         deadLetter.Payload,
	})
	if err != nil {
		return err
	}
	return producer.deadLetterWriter.WriteMessages(ctx, segmentio.Message{
		Key:   deadLetter.Key,
		Value: payload,
		Time:  deadLetter.FailedAt,
	})
}

func (producer *TelemetryProducer) PublishAnalytics(ctx context.Context, event domain.TelemetryAnalyticsEvent) error {
	payload, err := json.Marshal(struct {
		EventID        string    `json:"eventId"`
		SchemaVersion  int       `json:"schemaVersion"`
		VehicleID      string    `json:"vehicleId"`
		DriverID       string    `json:"driverId,omitempty"`
		OccurredAt     time.Time `json:"occurredAt"`
		SpeedKPH       float64   `json:"speedKph"`
		IgnitionOn     bool      `json:"ignitionOn"`
		Source         string    `json:"source"`
		DistanceMeters float64   `json:"distanceMeters"`
		StoppedSeconds float64   `json:"stoppedSeconds"`
	}{
		EventID:        event.EventID,
		SchemaVersion:  event.SchemaVersion,
		VehicleID:      event.VehicleID,
		DriverID:       event.DriverID,
		OccurredAt:     event.OccurredAt,
		SpeedKPH:       event.SpeedKPH,
		IgnitionOn:     event.IgnitionOn,
		Source:         event.Source,
		DistanceMeters: event.DistanceMeters,
		StoppedSeconds: event.StoppedSeconds,
	})
	if err != nil {
		return fmt.Errorf("marshal analytics event: %w", err)
	}
	return producer.analyticsWriter.WriteMessages(ctx, segmentio.Message{
		Key:   []byte(event.VehicleID),
		Value: payload,
		Time:  event.OccurredAt,
		Headers: []segmentio.Header{
			{Key: "event-id", Value: []byte(event.EventID)},
			{Key: "schema-version", Value: []byte(fmt.Sprint(event.SchemaVersion))},
		},
	})
}

func telemetryMessage(point domain.TelemetryPoint) (segmentio.Message, error) {
	payload, err := json.Marshal(eventFromDomain(point))
	if err != nil {
		return segmentio.Message{}, fmt.Errorf("marshal telemetry event: %w", err)
	}
	return segmentio.Message{
		Key:   []byte(point.VehicleID),
		Value: payload,
		Time:  point.OccurredAt,
		Headers: []segmentio.Header{
			{Key: "event-id", Value: []byte(point.EventID)},
			{Key: "schema-version", Value: []byte(fmt.Sprint(point.SchemaVersion))},
		},
	}, nil
}
