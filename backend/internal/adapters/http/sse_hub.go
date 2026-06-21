package http

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/carlos/fleet-monitoring/backend/internal/domain"
)

type streamEvent struct {
	eventType string
	id        string
	payload   any
}

type TelemetryHub struct {
	buffer      int
	mu          sync.RWMutex
	subscribers map[chan streamEvent]struct{}
	done        chan struct{}
	closeOnce   sync.Once
}

func NewTelemetryHub(buffer int) *TelemetryHub {
	return &TelemetryHub{
		buffer:      buffer,
		subscribers: make(map[chan streamEvent]struct{}),
		done:        make(chan struct{}),
	}
}

func (hub *TelemetryHub) Close() {
	hub.closeOnce.Do(func() {
		close(hub.done)
	})
}

func (hub *TelemetryHub) Publish(ctx context.Context, point domain.TelemetryPoint) error {
	return hub.publish(ctx, streamEvent{
		eventType: "telemetry",
		id:        fmt.Sprintf("telemetry:%s", point.EventID),
		payload:   telemetryFromDomain(point),
	})
}

func (hub *TelemetryHub) PublishAlert(ctx context.Context, alert domain.FleetAlert) error {
	return hub.publish(ctx, streamEvent{
		eventType: "alert",
		id:        fmt.Sprintf("alert:%s", alert.ID),
		payload:   alertFromDomain(alert),
	})
}

func (hub *TelemetryHub) publish(ctx context.Context, event streamEvent) error {
	hub.mu.RLock()
	defer hub.mu.RUnlock()
	for subscriber := range hub.subscribers {
		select {
		case subscriber <- event:
		default:
		case <-hub.done:
			return context.Canceled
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
	w.Header().Set("X-Accel-Buffering", "no")

	events := make(chan streamEvent, hub.buffer)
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
	keepalive := time.NewTicker(15 * time.Second)
	defer keepalive.Stop()

	for {
		select {
		case <-r.Context().Done():
			return
		case <-hub.done:
			return
		case <-keepalive.C:
			fmt.Fprint(w, ": keepalive\n\n")
			flusher.Flush()
		case event := <-events:
			payload, err := json.Marshal(event.payload)
			if err != nil {
				continue
			}
			fmt.Fprintf(w, "event: %s\n", event.eventType)
			fmt.Fprintf(w, "id: %s\n", event.id)
			fmt.Fprintf(w, "data: %s\n\n", payload)
			flusher.Flush()
		}
	}
}
