package kafka

import (
	"context"
	"errors"
	"testing"

	"github.com/carlos/fleet-monitoring/backend/internal/domain"
)

type flakyProcessor struct {
	failuresBeforeSuccess int
	calls                 int
	err                   error
}

func (processor *flakyProcessor) Process(_ context.Context, _ domain.TelemetryPoint) (bool, error) {
	processor.calls++
	if processor.calls <= processor.failuresBeforeSuccess {
		return false, processor.err
	}
	return true, nil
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
