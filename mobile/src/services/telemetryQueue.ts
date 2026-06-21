import type { Database } from "@nozbe/watermelondb";
import { Q } from "@nozbe/watermelondb";
import type { TelemetryQueueItem } from "../db/model/TelemetryQueueItem";

export type LocalTelemetryInput = {
  vehicleId: string;
  occurredAt: string;
  latitude: number;
  longitude: number;
  speedKph: number;
  headingDegrees: number;
  ignitionOn: boolean;
  source: string;
  metadata: Record<string, string>;
};

export async function enqueueTelemetry(database: Database, input: LocalTelemetryInput) {
  await database.write(async () => {
    await database.get<TelemetryQueueItem>("telemetry_queue").create((record) => {
      record.vehicleId = input.vehicleId;
      record.occurredAt = input.occurredAt;
      record.latitude = input.latitude;
      record.longitude = input.longitude;
      record.speedKph = input.speedKph;
      record.headingDegrees = input.headingDegrees;
      record.ignitionOn = input.ignitionOn;
      record.source = input.source;
      record.metadata = JSON.stringify(input.metadata);
      record.syncAttempts = 0;
      record.createdAt = Date.now();
    });
  });
}

export async function pendingTelemetry(database: Database, limit = 100) {
  return database.get<TelemetryQueueItem>("telemetry_queue").query(Q.sortBy("created_at", Q.asc), Q.take(limit)).fetch();
}
