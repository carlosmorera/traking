package http

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"

	"github.com/carlos/fleet-monitoring/backend/internal/domain"
)

type TelemetryHub struct {
	buffer      int
	mu          sync.RWMutex
	subscribers map[chan domain.TelemetryPoint]struct{}
}

func NewTelemetryHub(buffer int) *TelemetryHub {
	return &TelemetryHub{
		buffer:      buffer,
		subscribers: make(map[chan domain.TelemetryPoint]struct{}),
	}
}

func (hub *TelemetryHub) Publish(ctx context.Context, point domain.TelemetryPoint) error {
	hub.mu.RLock()
	defer hub.mu.RUnlock()
	for subscriber := range hub.subscribers {
		select {
		case subscriber <- point:
		default:
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	return nil
}

func (hub *TelemetryHub) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming unsupported", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	events := make(chan domain.TelemetryPoint, hub.buffer)
	hub.mu.Lock()
	hub.subscribers[events] = struct{}{}
	hub.mu.Unlock()
	defer func() {
		hub.mu.Lock()
		delete(hub.subscribers, events)
		hub.mu.Unlock()
		close(events)
	}()

	fmt.Fprint(w, ": connected\n\n")
	flusher.Flush()

	for {
		select {
		case <-r.Context().Done():
			return
		case point := <-events:
			payload, err := json.Marshal(telemetryFromDomain(point))
			if err != nil {
				continue
			}
			fmt.Fprintf(w, "event: telemetry\n")
			fmt.Fprintf(w, "id: %s:%d\n", point.VehicleID, point.OccurredAt.UnixNano())
			fmt.Fprintf(w, "data: %s\n\n", payload)
			flusher.Flush()
		}
	}
}
