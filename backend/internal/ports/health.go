package ports

import (
	"context"
	"time"
)

type DependencyHealthChecker interface {
	Name() string
	Check(ctx context.Context) error
}

type DependencyHealth struct {
	Name      string        `json:"name"`
	Ready     bool          `json:"ready"`
	Latency   time.Duration `json:"-"`
	LatencyMS float64       `json:"latencyMs"`
	Error     string        `json:"error,omitempty"`
}

type ReadinessReport struct {
	Status       string             `json:"status"`
	Dependencies []DependencyHealth `json:"dependencies"`
}

type ReadinessUseCase interface {
	Check(ctx context.Context) ReadinessReport
}
