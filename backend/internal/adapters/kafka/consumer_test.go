package kafka

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/carlos/fleet-monitoring/backend/internal/domain"
	"github.com/carlos/fleet-monitoring/backend/internal/ports"
	"github.com/segmentio/kafka-go"
)

type flakyProcessor struct {
	failuresBeforeSuccess int
	calls                 int
	err                   error
	onSuccess             func()
}

func (processor *flakyProcessor) Process(_ context.Context, _ domain.TelemetryPoint) (bool, error) {
	processor.calls++
	if processor.calls <= processor.failuresBeforeSuccess {
		return false, processor.err
	}
	if processor.onSuccess != nil {
		processor.onSuccess()
	}
	return true, nil
}

type recoveringMessageReader struct {
	fetchErrors int
	fetchCalls  int
	message     kafka.Message
	commits     int
}

type stubDeadLetterPublisher struct{}

func (*stubDeadLetterPublisher) PublishDeadLetter(context.Context, ports.DeadLetter) error {
	return nil
}

type flakyDeadLetterPublisher struct {
	failuresBeforeSuccess int
	calls                 int
}

func (publisher *flakyDeadLetterPublisher) PublishDeadLetter(context.Context, ports.DeadLetter) error {
	publisher.calls++
	if publisher.calls <= publisher.failuresBeforeSuccess {
		return errors.New("unknown topic or partition")
	}
	return nil
}

func (reader *recoveringMessageReader) FetchMessage(ctx context.Context) (kafka.Message, error) {
	reader.fetchCalls++
	if reader.fetchCalls <= reader.fetchErrors {
		return kafka.Message{}, errors.New("temporary topic metadata failure")
	}
	if reader.fetchCalls == reader.fetchErrors+1 {
		return reader.message, nil
	}
	<-ctx.Done()
	return kafka.Message{}, ctx.Err()
}

func (reader *recoveringMessageReader) CommitMessages(_ context.Context, _ ...kafka.Message) error {
	reader.commits++
	return nil
}

func (reader *recoveringMessageReader) Close() error {
	return nil
}

func TestProcessWithRetryRetriesTransientFailure(t *testing.T) {
	processor := &flakyProcessor{
		failuresBeforeSuccess: 2,
		err:                   errors.New("temporary database failure"),
	}
	consumer := &TelemetryConsumer{processor: processor}

	if err := consumer.processWithRetry(context.Background(), domain.TelemetryPoint{}); err != nil {
		t.Fatalf("processWithRetry returned error: %v", err)
	}
	if processor.calls != 3 {
		t.Fatalf("expected 3 attempts, got %d", processor.calls)
	}
}

func TestProcessWithRetryDoesNotRetryPermanentFailure(t *testing.T) {
	processor := &flakyProcessor{
		failuresBeforeSuccess: 3,
		err:                   domain.ErrInvalidVehicleID,
	}
	consumer := &TelemetryConsumer{processor: processor}

	if err := consumer.processWithRetry(context.Background(), domain.TelemetryPoint{}); !errors.Is(err, domain.ErrInvalidVehicleID) {
		t.Fatalf("expected permanent validation error, got %v", err)
	}
	if processor.calls != 1 {
		t.Fatalf("expected 1 attempt, got %d", processor.calls)
	}
}

func TestConsumerHealthReflectsRunState(t *testing.T) {
	consumer := &TelemetryConsumer{}
	if err := consumer.Check(context.Background()); err == nil {
		t.Fatal("expected stopped consumer to be unhealthy")
	}

	consumer.running.Store(true)
	if err := consumer.Check(context.Background()); err != nil {
		t.Fatalf("expected running consumer to be healthy, got %v", err)
	}

	consumer.running.Store(false)
	consumer.healthMu.Lock()
	consumer.lastRunError = errors.New("fetch failed")
	consumer.healthMu.Unlock()
	if err := consumer.Check(context.Background()); err == nil || err.Error() != "fetch failed" {
		t.Fatalf("expected last run error, got %v", err)
	}
}

func TestConsumerRetriesTransientFetchFailure(t *testing.T) {
	point := domain.TelemetryPoint{
		EventID:        "evt-fetch-recovery",
		SchemaVersion:  1,
		VehicleID:      "veh-fetch-recovery",
		OccurredAt:     time.Now().UTC(),
		Latitude:       4.65,
		Longitude:      -74.08,
		SpeedKPH:       10,
		HeadingDegrees: 90,
		IgnitionOn:     true,
		Source:         "consumer-test",
	}
	payload, err := json.Marshal(eventFromDomain(point))
	if err != nil {
		t.Fatalf("marshal event: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	processor := &flakyProcessor{onSuccess: cancel}
	reader := &recoveringMessageReader{
		fetchErrors: 2,
		message:     kafka.Message{Value: payload},
	}
	consumer := &TelemetryConsumer{
		reader:              reader,
		processor:           processor,
		deadLetterPublisher: &stubDeadLetterPublisher{},
		logger:              slog.New(slog.NewTextHandler(io.Discard, nil)),
		fetchRetryDelay:     time.Millisecond,
	}

	if err := consumer.Run(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context cancellation, got %v", err)
	}
	if reader.fetchCalls < 3 {
		t.Fatalf("expected at least three fetch attempts, got %d", reader.fetchCalls)
	}
	if processor.calls != 1 || reader.commits != 1 {
		t.Fatalf("expected one processed and committed message, got process=%d commits=%d", processor.calls, reader.commits)
	}
}

func TestDeadLetterRetriesTransientTopicCreationFailure(t *testing.T) {
	publisher := &flakyDeadLetterPublisher{failuresBeforeSuccess: 2}
	consumer := &TelemetryConsumer{
		deadLetterPublisher:  publisher,
		logger:               slog.New(slog.NewTextHandler(io.Discard, nil)),
		deadLetterRetryDelay: time.Millisecond,
	}

	err := consumer.deadLetter(context.Background(), kafka.Message{
		Topic:     "vehicle.telemetry.v1",
		Partition: 0,
		Offset:    12,
		Value:     []byte("{invalid"),
	}, errors.New("invalid payload"))
	if err != nil {
		t.Fatalf("deadLetter returned error: %v", err)
	}
	if publisher.calls != 3 {
		t.Fatalf("expected three dead-letter attempts, got %d", publisher.calls)
	}
}
