import type { TelemetryQueuePort } from "../ports/telemetryQueue";
import type {
  ConnectivityPort,
  TelemetryTransportPort
} from "../ports/telemetryTransport";

type QueueObserver = (pendingCount: number) => void;

const BATCH_SIZE = 100;

export class TelemetrySyncWorker {
  private timer?: ReturnType<typeof setInterval>;
  private running = false;
  private rerunRequested = false;

  constructor(
    private readonly queue: TelemetryQueuePort,
    private readonly transport: TelemetryTransportPort,
    private readonly connectivity: ConnectivityPort
  ) {}

  start(observer: QueueObserver) {
    const tick = () => void this.flushOnce(observer);
    this.timer = setInterval(tick, 15000);
    const unsubscribeConnectivity = this.connectivity.subscribe((online) => {
      if (online) tick();
    });
    tick();
    return () => {
      if (this.timer) clearInterval(this.timer);
      this.timer = undefined;
      unsubscribeConnectivity();
    };
  }

  async flushOnce(observer: QueueObserver = () => undefined): Promise<void> {
    if (this.running) {
      this.rerunRequested = true;
      return;
    }
    this.running = true;
    try {
      do {
        this.rerunRequested = false;
        await this.drainPendingTelemetry(observer);
      } while (this.rerunRequested);
    } finally {
      this.running = false;
    }
  }

  private async drainPendingTelemetry(observer: QueueObserver): Promise<void> {
    observer(await this.queue.countPending());
    if (!await this.connectivity.isOnline()) return;

    while (await this.connectivity.isOnline()) {
      const beforeCount = await this.queue.countPending();
      observer(beforeCount);
      if (beforeCount === 0) return;

      const items = await this.queue.pending(BATCH_SIZE);
      if (items.length === 0) {
        observer(0);
        return;
      }

      try {
        const acknowledgements = await this.transport.publishBatch(items);
        await this.queue.applyAcknowledgements(acknowledgements);
      } catch (error) {
        const message = error instanceof Error ? error.message : "telemetry transport failed";
        await this.queue.recordTransportFailure(items.map((item) => item.eventId), message);
        observer(await this.queue.countPending());
        return;
      }

      const afterCount = await this.queue.countPending();
      observer(afterCount);
      if (afterCount === 0 || afterCount >= beforeCount) return;
    }
  }
}
