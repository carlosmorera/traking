package ports

import (
	"context"
	"time"

	"github.com/carlos/fleet-monitoring/backend/internal/domain"
)

type TelemetryIngestUseCase interface {
	Ingest(ctx context.Context, point domain.TelemetryPoint) (domain.TelemetryPoint, error)
	IngestBatch(ctx context.Context, points []domain.TelemetryPoint) []PublishResult
}

type TelemetryProcessUseCase interface {
	Process(ctx context.Context, point domain.TelemetryPoint) (inserted bool, err error)
}

// TelemetryCommandPublisher is the outbound boundary used by synchronous
// transports to hand accepted telemetry to the asynchronous ingestion stream.
// Batch publication is explicit so mobile synchronization can receive
// per-event outcomes without coupling the application to Kafka APIs.
type TelemetryCommandPublisher interface {
	Publish(ctx context.Context, point domain.TelemetryPoint) error
	PublishBatch(ctx context.Context, points []domain.TelemetryPoint) []PublishResult
}

type PublishResult struct {
	Point domain.TelemetryPoint
	Err   error
}

type TelemetryRepository interface {
	Save(ctx context.Context, point domain.TelemetryPoint) error
	LatestByVehicle(ctx context.Context, vehicleID string) (domain.TelemetryPoint, error)
}

// IdempotentTelemetryRepository persists an event only when its EventID has not
// been observed. The inserted flag lets consumers acknowledge duplicates
// without emitting the same real-time event twice.
type IdempotentTelemetryRepository interface {
	SaveIfAbsent(ctx context.Context, point domain.TelemetryPoint) (inserted bool, err error)
}

// TelemetryProcessingRepository atomically persists telemetry and its
// corresponding analytics outbox record. Implementations must not leave an
// event marked as deduplicated when the telemetry row was not stored.
type TelemetryProcessingRepository interface {
	PersistWithAnalytics(
		ctx context.Context,
		point domain.TelemetryPoint,
		analytics domain.TelemetryAnalyticsEvent,
	) (inserted bool, err error)
}

// TelemetryAnalyticsOutbox exposes durable analytics deliveries. Publication
// is at-least-once: a crash after Kafka accepts a message but before
// MarkAnalyticsPublished may cause a replay with the same eventId.
type TelemetryAnalyticsOutbox interface {
	PendingAnalytics(ctx context.Context, limit int) ([]domain.TelemetryAnalyticsEvent, error)
	MarkAnalyticsPublished(ctx context.Context, eventID string) error
	RecordAnalyticsFailure(ctx context.Context, eventID, cause string, retryAt time.Time) error
}

// TelemetryHistoryRepository exposes the immediately preceding point needed to
// derive stateful analytics without leaking SQL into the application layer.
type TelemetryHistoryRepository interface {
	PreviousByVehicle(ctx context.Context, vehicleID string, before time.Time) (domain.TelemetryPoint, error)
}

// FleetSnapshotRepository returns the latest persisted point per vehicle for
// initial UI hydration. The explicit limit bounds query and response size;
// real-time updates continue through SSE after the snapshot is loaded.
type FleetSnapshotRepository interface {
	LatestFleet(ctx context.Context, limit int) ([]domain.TelemetryPoint, error)
}

type TelemetryPublisher interface {
	Publish(ctx context.Context, point domain.TelemetryPoint) error
}

// FleetAlertPublisher emits typed operational alerts independently from raw
// telemetry, allowing SSE clients to subscribe to explicit `alert` events
// without reimplementing business rules in the UI.
type FleetAlertPublisher interface {
	PublishAlert(ctx context.Context, alert domain.FleetAlert) error
}

// TelemetryAnalyticsPublisher sends enriched, immutable metrics to the stream
// consumed by OLAP systems. It is separate from the raw command publisher so
// Druid never depends on partially processed telemetry.
type TelemetryAnalyticsPublisher interface {
	PublishAnalytics(ctx context.Context, event domain.TelemetryAnalyticsEvent) error
}

type DeadLetter struct {
	SourceTopic     string
	SourcePartition int
	SourceOffset    int64
	Key             []byte
	Payload         []byte
	Cause           string
	FailedAt        time.Time
}

type DeadLetterPublisher interface {
	PublishDeadLetter(ctx context.Context, deadLetter DeadLetter) error
}
