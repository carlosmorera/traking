export const CURRENT_TELEMETRY_SCHEMA_VERSION = 1;

export type TelemetryDraft = {
  vehicleId: string;
  driverId?: string;
  occurredAt: string;
  latitude: number;
  longitude: number;
  speedKph: number;
  headingDegrees: number;
  ignitionOn: boolean;
  source: string;
  metadata: Record<string, string>;
};

export type QueuedTelemetry = TelemetryDraft & {
  queueId: string;
  eventId: string;
  schemaVersion: typeof CURRENT_TELEMETRY_SCHEMA_VERSION;
  deviceId: string;
  syncAttempts: number;
  lastError?: string;
  createdAt: number;
};

export type TelemetryAcknowledgement =
  | {
      eventId: string;
      status: "accepted";
    }
  | {
      eventId: string;
      status: "rejected";
      error: string;
      retryable: boolean;
    };
