package resilience

import (
	"context"
	"errors"
	"sync"
	"time"
)

var ErrCircuitOpen = errors.New("circuit breaker is open")

type State string

const (
	StateClosed   State = "closed"
	StateOpen     State = "open"
	StateHalfOpen State = "half_open"
)

type CircuitBreaker struct {
	mu               sync.Mutex
	state            State
	failureCount     int
	failureLimit     int
	openedAt         time.Time
	cooldown         time.Duration
	halfOpenInFlight bool
	now              func() time.Time
}

func NewCircuitBreaker(failureLimit int, cooldown time.Duration) *CircuitBreaker {
	if failureLimit <= 0 {
		failureLimit = 3
	}
	if cooldown <= 0 {
		cooldown = 5 * time.Second
	}
	return &CircuitBreaker{
		state:        StateClosed,
		failureLimit: failureLimit,
		cooldown:     cooldown,
		now:          time.Now,
	}
}

// Execute admits normal traffic while closed and exactly one probe while
// half-open. A successful probe closes the circuit; a failed probe opens it for
// another cooldown, preventing a recovering dependency from being flooded.
func (breaker *CircuitBreaker) Execute(ctx context.Context, operation func(context.Context) error) error {
	if !breaker.allowRequest() {
		return ErrCircuitOpen
	}

	err := operation(ctx)
	breaker.recordResult(err)
	return err
}

func (breaker *CircuitBreaker) State() State {
	breaker.mu.Lock()
	defer breaker.mu.Unlock()
	breaker.transitionToHalfOpenIfReady()
	return breaker.state
}

func (breaker *CircuitBreaker) allowRequest() bool {
	breaker.mu.Lock()
	defer breaker.mu.Unlock()

	breaker.transitionToHalfOpenIfReady()
	switch breaker.state {
	case StateOpen:
		return false
	case StateHalfOpen:
		if breaker.halfOpenInFlight {
			return false
		}
		breaker.halfOpenInFlight = true
	}
	return true
}

func (breaker *CircuitBreaker) transitionToHalfOpenIfReady() {
	if breaker.state == StateOpen && !breaker.now().Before(breaker.openedAt.Add(breaker.cooldown)) {
		breaker.state = StateHalfOpen
		breaker.halfOpenInFlight = false
	}
}

func (breaker *CircuitBreaker) recordResult(err error) {
	breaker.mu.Lock()
	defer breaker.mu.Unlock()

	if err == nil {
		breaker.state = StateClosed
		breaker.failureCount = 0
		breaker.openedAt = time.Time{}
		breaker.halfOpenInFlight = false
		return
	}

	if breaker.state == StateHalfOpen {
		breaker.open()
		return
	}

	breaker.failureCount++
	if breaker.failureCount >= breaker.failureLimit {
		breaker.open()
	}
}

func (breaker *CircuitBreaker) open() {
	breaker.state = StateOpen
	breaker.failureCount = 0
	breaker.openedAt = breaker.now()
	breaker.halfOpenInFlight = false
}
