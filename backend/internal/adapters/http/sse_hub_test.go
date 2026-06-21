package http

import (
	"bufio"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/carlos/fleet-monitoring/backend/internal/domain"
)

func TestTelemetryHubStreamsTelemetryAndAlertEvents(t *testing.T) {
	hub := NewTelemetryHub(8)
	server := httptest.NewServer(hub)
	defer server.Close()

	request, err := http.NewRequestWithContext(context.Background(), http.MethodGet, server.URL, nil)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatalf("open stream: %v", err)
	}
	defer response.Body.Close()

	reader := bufio.NewReader(response.Body)
	connected, err := reader.ReadString('\n')
	if err != nil || !strings.Contains(connected, "connected") {
		t.Fatalf("expected connected comment, line=%q err=%v", connected, err)
	}
	_, _ = reader.ReadString('\n')

	point := domain.TelemetryPoint{
		EventID:    "evt-stream",
		VehicleID:  "veh-stream",
		OccurredAt: time.Now().UTC(),
	}
	alert := domain.FleetAlert{
		ID:          "evt-stream:speeding",
		Type:        domain.AlertTypeSpeeding,
		Severity:    domain.AlertSeverityCritical,
		VehicleID:   point.VehicleID,
		OccurredAt:  point.OccurredAt,
		Message:     "Exceso de velocidad: 95.0 km/h",
		TelemetryID: point.EventID,
	}
	if err := hub.Publish(context.Background(), point); err != nil {
		t.Fatalf("publish telemetry: %v", err)
	}
	if err := hub.PublishAlert(context.Background(), alert); err != nil {
		t.Fatalf("publish alert: %v", err)
	}

	payload, err := readUntil(reader, "event: alert", 2*time.Second)
	if err != nil {
		t.Fatalf("read events: %v", err)
	}
	if !strings.Contains(payload, "event: telemetry") ||
		!strings.Contains(payload, "id: telemetry:evt-stream") ||
		!strings.Contains(payload, "event: alert") ||
		!strings.Contains(payload, `"severity":"critical"`) {
		t.Fatalf("unexpected SSE payload:\n%s", payload)
	}
}

func TestTelemetryHubCloseTerminatesActiveStream(t *testing.T) {
	hub := NewTelemetryHub(1)
	server := httptest.NewServer(hub)
	defer server.Close()

	response, err := http.Get(server.URL)
	if err != nil {
		t.Fatalf("open stream: %v", err)
	}
	defer response.Body.Close()
	reader := bufio.NewReader(response.Body)
	_, _ = reader.ReadString('\n')
	_, _ = reader.ReadString('\n')

	hub.Close()
	readResult := make(chan error, 1)
	go func() {
		_, err := reader.ReadString('\n')
		readResult <- err
	}()
	select {
	case err := <-readResult:
		if err == nil {
			t.Fatal("expected stream to close")
		}
	case <-time.After(time.Second):
		t.Fatal("stream did not close after hub.Close")
	}
}

func readUntil(reader *bufio.Reader, target string, timeout time.Duration) (string, error) {
	type result struct {
		value string
		err   error
	}
	resultChannel := make(chan result, 1)
	go func() {
		var builder strings.Builder
		for {
			line, err := reader.ReadString('\n')
			builder.WriteString(line)
			if err != nil {
				resultChannel <- result{value: builder.String(), err: err}
				return
			}
			if strings.Contains(builder.String(), target) {
				for index := 0; index < 3; index++ {
					line, err = reader.ReadString('\n')
					builder.WriteString(line)
					if err != nil && err != io.EOF {
						resultChannel <- result{value: builder.String(), err: err}
						return
					}
				}
				resultChannel <- result{value: builder.String()}
				return
			}
		}
	}()
	select {
	case result := <-resultChannel:
		return result.value, result.err
	case <-time.After(timeout):
		return "", context.DeadlineExceeded
	}
}
