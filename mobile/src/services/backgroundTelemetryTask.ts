import type { TelemetryQueuePort } from "../ports/telemetryQueue";
import type {
  BackgroundLocationSample,
  BackgroundTelemetryTaskPort
} from "../ports/backgroundTelemetry";
import type { TelemetrySyncWorker } from "./syncWorker";
import { locationQuality } from "../domain/locationQuality";

export class QueueingBackgroundTelemetryTask implements BackgroundTelemetryTaskPort {
  constructor(
    private readonly queue: TelemetryQueuePort,
    private readonly syncWorker: TelemetrySyncWorker,
    private readonly vehicleId: string
  ) {}

  async process(samples: BackgroundLocationSample[]): Promise<void> {
    const deliverableSamples = samples.filter((sample) =>
      locationQuality(sample.accuracyMeters ?? null) !== "unusable"
    );
    for (const sample of deliverableSamples) {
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
          accuracyMeters: String(sample.accuracyMeters ?? ""),
          locationQuality: locationQuality(sample.accuracyMeters ?? null)
        }
      });
    }

    // The OS wake-up window is finite. Perform one bounded batch attempt after
    // every sample is durable; failures remain in WatermelonDB for foreground
    // or future background retries.
    if (deliverableSamples.length > 0) {
      await this.syncWorker.flushOnce();
    }
  }
}
