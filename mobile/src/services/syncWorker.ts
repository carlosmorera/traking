import NetInfo from "@react-native-community/netinfo";
import type { Database } from "@nozbe/watermelondb";
import { pendingTelemetry } from "./telemetryQueue";
import type { TelemetryQueueItem } from "../db/model/TelemetryQueueItem";

type QueueObserver = (pendingCount: number) => void;

export class TelemetrySyncWorker {
  private timer?: ReturnType<typeof setInterval>;
  private running = false;

  constructor(private readonly database: Database, private readonly apiURL: string) {}

  start(observer: QueueObserver) {
    const tick = () => void this.flush(observer);
    this.timer = setInterval(tick, 15000);
    tick();
    return () => {
      if (this.timer) clearInterval(this.timer);
    };
  }

  private async flush(observer: QueueObserver) {
    if (this.running) return;
    this.running = true;
    try {
      const network = await NetInfo.fetch();
      const items = await pendingTelemetry(this.database, 100);
      observer(items.length);
      if (!network.isConnected || items.length === 0) return;

      const response = await fetch(`${this.apiURL}/api/v1/telemetry/bulk`, {
        method: "POST",
        headers: { "content-type": "application/json" },
        body: JSON.stringify({ telemetry: items.map(toPayload) })
      });

      if (response.ok) {
        await this.database.write(async () => {
          await Promise.all(items.map((item) => item.destroyPermanently()));
        });
        observer(0);
        return;
      }

      await this.database.write(async () => {
        await Promise.all(items.map((item) => item.update((record) => { record.syncAttempts += 1; })));
      });
    } finally {
      this.running = false;
    }
  }
}

function toPayload(item: TelemetryQueueItem) {
  return {
    vehicleId: item.vehicleId,
    occurredAt: item.occurredAt,
    latitude: item.latitude,
    longitude: item.longitude,
    speedKph: item.speedKph,
    headingDegrees: item.headingDegrees,
    ignitionOn: item.ignitionOn,
    source: item.source,
    metadata: JSON.parse(item.metadata || "{}")
  };
}
