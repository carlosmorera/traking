import type {
  QueuedTelemetry,
  TelemetryAcknowledgement,
  TelemetryDraft
} from "../domain/telemetry";

export interface TelemetryQueuePort {
  enqueue(draft: TelemetryDraft): Promise<QueuedTelemetry>;
  pending(limit: number): Promise<QueuedTelemetry[]>;
  countPending(): Promise<number>;

  /**
   * Applies server results by event identity. Accepted records are removed;
   * rejected records remain persisted with their cause and incremented attempt
   * count so one invalid point cannot discard the rest of a batch.
   */
  applyAcknowledgements(acknowledgements: TelemetryAcknowledgement[]): Promise<void>;

  recordTransportFailure(eventIds: string[], error: string): Promise<void>;
}
