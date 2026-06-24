import type {
  QueuedTelemetry,
  TelemetryAcknowledgement
} from "../domain/telemetry";

export interface TelemetryTransportPort {
  publishBatch(events: QueuedTelemetry[]): Promise<TelemetryAcknowledgement[]>;
}

export interface ConnectivityPort {
  isOnline(): Promise<boolean>;
  subscribe(listener: (online: boolean) => void): () => void;
}
