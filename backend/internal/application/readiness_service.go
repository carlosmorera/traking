package application

import (
	"context"
	"time"

	"github.com/carlos/fleet-monitoring/backend/internal/ports"
)

type ReadinessService struct {
	checkers []ports.DependencyHealthChecker
	timeout  time.Duration
	now      func() time.Time
}

func NewReadinessService(timeout time.Duration, checkers ...ports.DependencyHealthChecker) *ReadinessService {
	if timeout <= 0 {
		timeout = 2 * time.Second
	}
	return &ReadinessService{
		checkers: checkers,
		timeout:  timeout,
		now:      time.Now,
	}
}

// Check runs dependency probes concurrently so readiness latency is bounded by
// the slowest dependency rather than the sum of all dependency timeouts.
func (service *ReadinessService) Check(ctx context.Context) ports.ReadinessReport {
	type result struct {
		index  int
		health ports.DependencyHealth
	}

	results := make(chan result, len(service.checkers))
	for index, checker := range service.checkers {
		go func(index int, checker ports.DependencyHealthChecker) {
			startedAt := service.now()
			checkCtx, cancel := context.WithTimeout(ctx, service.timeout)
			err := checker.Check(checkCtx)
			cancel()
			latency := service.now().Sub(startedAt)
			health := ports.DependencyHealth{
				Name:      checker.Name(),
				Ready:     err == nil,
				Latency:   latency,
				LatencyMS: float64(latency.Microseconds()) / 1000,
			}
			if err != nil {
				health.Error = err.Error()
			}
			results <- result{index: index, health: health}
		}(index, checker)
	}

	report := ports.ReadinessReport{
		Status:       "ready",
		Dependencies: make([]ports.DependencyHealth, len(service.checkers)),
	}
	for range service.checkers {
		result := <-results
		report.Dependencies[result.index] = result.health
		if !result.health.Ready {
			report.Status = "not_ready"
		}
	}
	return report
}
