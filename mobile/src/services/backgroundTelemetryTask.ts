import type { TelemetryQueuePort } from "../ports/telemetryQueue";
import type {
  BackgroundLocationSample,
  BackgroundTelemetryTaskPort
} from "../ports/backgroundTelemetry";
import type { TelemetrySyncWorker } from "./syncWorker";

export class QueueingBackgroundTelemetryTask implements BackgroundTelemetryTaskPort {
  constructor(
    private readonly queue: TelemetryQueuePort,
    private readonly syncWorker: TelemetrySyncWorker,
    private readonly vehicleId: string
  ) {}

  async process(samples: BackgroundLocationSample[]): Promise<void> {
    for (const sample of samples) {
      await this.queue.enqueue({
        vehicleId: this.vehicleId,
        occurredAt: sample.occurredAt,
        latitude: sample.latitude,
        longitude: sample.longitude,
        speedKph: sample.speedKph,
        headingDegrees: sample.headingDegrees,
        ignitionOn: true,
        source: "driver-mobile-background",
        metadata: {
          accuracyMeters: String(sample.accuracyMeters ?? "")
        }
      });
    }

    // The OS wake-up window is finite. Perform one bounded batch attempt after
    // every sample is durable; failures remain in WatermelonDB for foreground
    // or future background retries.
    await this.syncWorker.flushOnce();
  }
}
