package application

import (
	"context"
	"errors"
	"testing"
	"time"
)

type healthCheckerStub struct {
	name  string
	delay time.Duration
	err   error
}

func (checker healthCheckerStub) Name() string {
	return checker.name
}

func (checker healthCheckerStub) Check(ctx context.Context) error {
	timer := time.NewTimer(checker.delay)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return checker.err
	}
}

func TestReadinessServiceReportsDependencyFailure(t *testing.T) {
	service := NewReadinessService(
		time.Second,
		healthCheckerStub{name: "timescaledb"},
		healthCheckerStub{name: "kafka", err: errors.New("broker unavailable")},
	)

	report := service.Check(context.Background())

	if report.Status != "not_ready" {
		t.Fatalf("expected not_ready, got %s", report.Status)
	}
	if len(report.Dependencies) != 2 || !report.Dependencies[0].Ready || report.Dependencies[1].Ready {
		t.Fatalf("unexpected dependencies: %#v", report.Dependencies)
	}
}

func TestReadinessServiceChecksDependenciesConcurrently(t *testing.T) {
	service := NewReadinessService(
		time.Second,
		healthCheckerStub{name: "timescaledb", delay: 80 * time.Millisecond},
		healthCheckerStub{name: "kafka", delay: 80 * time.Millisecond},
	)

	startedAt := time.Now()
	report := service.Check(context.Background())
	elapsed := time.Since(startedAt)

	if report.Status != "ready" {
		t.Fatalf("expected ready, got %s", report.Status)
	}
	if elapsed >= 140*time.Millisecond {
		t.Fatalf("expected concurrent checks, took %s", elapsed)
	}
}

func TestReadinessServiceTimesOutDependency(t *testing.T) {
	service := NewReadinessService(
		20*time.Millisecond,
		healthCheckerStub{name: "kafka", delay: time.Second},
	)

	report := service.Check(context.Background())

	if report.Status != "not_ready" || report.Dependencies[0].Error != context.DeadlineExceeded.Error() {
		t.Fatalf("expected timeout report, got %#v", report)
	}
}
