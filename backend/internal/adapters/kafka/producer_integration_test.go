//go:build integration

package kafka

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/carlos/fleet-monitoring/backend/internal/domain"
	segmentio "github.com/segmentio/kafka-go"
)

func TestTelemetryProducerPublishesVersionedEvent(t *testing.T) {
	broker := os.Getenv("INTEGRATION_KAFKA_BROKER")
	if broker == "" {
		broker = "localhost:19092"
	}
	suffix := time.Now().UTC().UnixNano()
	topic := fmt.Sprintf("telemetry-integration-%d", suffix)
	dlqTopic := fmt.Sprintf("telemetry-integration-dlq-%d", suffix)
	analyticsTopic := fmt.Sprintf("telemetry-integration-analytics-%d", suffix)
	adminConnection, err := segmentio.Dial("tcp", broker)
	if err != nil {
		t.Fatalf("dial kafka admin: %v", err)
	}
	if err := adminConnection.CreateTopics(
		segmentio.TopicConfig{Topic: topic, NumPartitions: 1, ReplicationFactor: 1},
		segmentio.TopicConfig{Topic: dlqTopic, NumPartitions: 1, ReplicationFactor: 1},
		segmentio.TopicConfig{Topic: analyticsTopic, NumPartitions: 1, ReplicationFactor: 1},
	); err != nil {
		_ = adminConnection.Close()
		t.Fatalf("create topics: %v", err)
	}
	if err := adminConnection.Close(); err != nil {
		t.Fatalf("close kafka admin: %v", err)
	}

	producer := NewTelemetryProducer(ProducerConfig{
		Brokers:         []string{broker},
		TelemetryTopic:  topic,
		DeadLetterTopic: dlqTopic,
		AnalyticsTopic:  analyticsTopic,
	})
	defer producer.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	point := domain.TelemetryPoint{
		EventID:        fmt.Sprintf("evt-%d", suffix),
		SchemaVersion:  domain.CurrentTelemetrySchemaVersion,
		VehicleID:      fmt.Sprintf("veh-%d", suffix),
		OccurredAt:     time.Now().UTC(),
		Latitude:       4.62,
		Longitude:      -74.08,
		HeadingDegrees: 90,
		Source:         "integration-test",
		ReceivedAt:     time.Now().UTC(),
		Metadata:       map[string]string{},
	}
	if err := producer.Publish(ctx, point); err != nil {
		t.Fatalf("Publish: %v", err)
	}
	if err := producer.Check(ctx); err != nil {
		t.Fatalf("producer readiness: %v", err)
	}

	reader := segmentio.NewReader(segmentio.ReaderConfig{
		Brokers:   []string{broker},
		Topic:     topic,
		Partition: 0,
		MinBytes:  1,
		MaxBytes:  1e6,
	})
	defer reader.Close()

	message, err := reader.ReadMessage(ctx)
	if err != nil {
		t.Fatalf("ReadMessage: %v", err)
	}
	var event telemetryEvent
	if err := json.Unmarshal(message.Value, &event); err != nil {
		t.Fatalf("decode event: %v", err)
	}
	if event.EventID != point.EventID || event.SchemaVersion != point.SchemaVersion {
		t.Fatalf("unexpected event: %#v", event)
	}

	analytics := domain.BuildTelemetryAnalytics(point, nil)
	analytics.DistanceMeters = 42.5
	analytics.StoppedSeconds = 30
	if err := producer.PublishAnalytics(ctx, analytics); err != nil {
		t.Fatalf("PublishAnalytics: %v", err)
	}
	analyticsReader := segmentio.NewReader(segmentio.ReaderConfig{
		Brokers:   []string{broker},
		Topic:     analyticsTopic,
		Partition: 0,
		MinBytes:  1,
		MaxBytes:  1e6,
	})
	defer analyticsReader.Close()
	analyticsMessage, err := analyticsReader.ReadMessage(ctx)
	if err != nil {
		t.Fatalf("read analytics message: %v", err)
	}
	var analyticsPayload struct {
		EventID        string  `json:"eventId"`
		DistanceMeters float64 `json:"distanceMeters"`
		StoppedSeconds float64 `json:"stoppedSeconds"`
	}
	if err := json.Unmarshal(analyticsMessage.Value, &analyticsPayload); err != nil {
		t.Fatalf("decode analytics event: %v", err)
	}
	if analyticsPayload.EventID != point.EventID ||
		analyticsPayload.DistanceMeters != 42.5 ||
		analyticsPayload.StoppedSeconds != 30 {
		t.Fatalf("unexpected analytics event: %#v", analyticsPayload)
	}
}
