import type { TelemetryQueuePort } from "../ports/telemetryQueue";
import type {
  ConnectivityPort,
  TelemetryTransportPort
} from "../ports/telemetryTransport";

type QueueObserver = (pendingCount: number) => void;

export class TelemetrySyncWorker {
  private timer?: ReturnType<typeof setInterval>;
  private running = false;

  constructor(
    private readonly queue: TelemetryQueuePort,
    private readonly transport: TelemetryTransportPort,
    private readonly connectivity: ConnectivityPort
  ) {}

  start(observer: QueueObserver) {
    const tick = () => void this.flushOnce(observer);
    this.timer = setInterval(tick, 15000);
    tick();
    return () => {
      if (this.timer) clearInterval(this.timer);
    };
  }

  async flushOnce(observer: QueueObserver = () => undefined): Promise<void> {
    if (this.running) return;
    this.running = true;
    try {
      const items = await this.queue.pending(100);
      observer(items.length);
      if (items.length === 0 || !await this.connectivity.isOnline()) return;

      try {
        const acknowledgements = await this.transport.publishBatch(items);
        await this.queue.applyAcknowledgements(acknowledgements);
      } catch (error) {
        const message = error instanceof Error ? error.message : "telemetry transport failed";
        await this.queue.recordTransportFailure(items.map((item) => item.eventId), message);
      }
      observer(await this.queue.countPending());
    } finally {
      this.running = false;
    }
  }
}
