package resilience

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestCircuitBreakerOpensAfterFailureLimit(t *testing.T) {
	breaker := NewCircuitBreaker(2, time.Minute)
	failure := errors.New("dependency failed")

	for attempt := 0; attempt < 2; attempt++ {
		if err := breaker.Execute(context.Background(), func(context.Context) error { return failure }); !errors.Is(err, failure) {
			t.Fatalf("expected dependency failure, got %v", err)
		}
	}
	if breaker.State() != StateOpen {
		t.Fatalf("expected open state, got %s", breaker.State())
	}
	if err := breaker.Execute(context.Background(), func(context.Context) error { return nil }); !errors.Is(err, ErrCircuitOpen) {
		t.Fatalf("expected ErrCircuitOpen, got %v", err)
	}
}

func TestCircuitBreakerAllowsSingleConcurrentHalfOpenProbe(t *testing.T) {
	breaker := NewCircuitBreaker(1, time.Second)
	now := time.Date(2026, time.June, 20, 20, 0, 0, 0, time.UTC)
	breaker.now = func() time.Time { return now }
	_ = breaker.Execute(context.Background(), func(context.Context) error { return errors.New("failed") })
	now = now.Add(time.Second)

	probeStarted := make(chan struct{})
	releaseProbe := make(chan struct{})
	var calls atomic.Int32
	var waitGroup sync.WaitGroup
	results := make(chan error, 8)

	for index := 0; index < 8; index++ {
		waitGroup.Add(1)
		go func() {
			defer waitGroup.Done()
			results <- breaker.Execute(context.Background(), func(context.Context) error {
				if calls.Add(1) == 1 {
					close(probeStarted)
				}
				<-releaseProbe
				return nil
			})
		}()
	}

	<-probeStarted
	time.Sleep(20 * time.Millisecond)
	close(releaseProbe)
	waitGroup.Wait()
	close(results)

	var openErrors int
	for err := range results {
		if errors.Is(err, ErrCircuitOpen) {
			openErrors++
		}
	}
	if calls.Load() != 1 {
		t.Fatalf("expected one half-open probe, got %d", calls.Load())
	}
	if openErrors != 7 {
		t.Fatalf("expected seven rejected calls, got %d", openErrors)
	}
	if breaker.State() != StateClosed {
		t.Fatalf("expected successful probe to close circuit, got %s", breaker.State())
	}
}

func TestCircuitBreakerFailedProbeReopensCircuit(t *testing.T) {
	breaker := NewCircuitBreaker(1, time.Second)
	now := time.Date(2026, time.June, 20, 20, 0, 0, 0, time.UTC)
	breaker.now = func() time.Time { return now }
	_ = breaker.Execute(context.Background(), func(context.Context) error { return errors.New("failed") })
	now = now.Add(time.Second)

	probeErr := errors.New("probe failed")
	if err := breaker.Execute(context.Background(), func(context.Context) error { return probeErr }); !errors.Is(err, probeErr) {
		t.Fatalf("expected failed probe, got %v", err)
	}
	if breaker.State() != StateOpen {
		t.Fatalf("expected reopened circuit, got %s", breaker.State())
	}
}
