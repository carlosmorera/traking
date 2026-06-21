import { Q, type Database } from "@nozbe/watermelondb";
import type { TelemetryQueueItem } from "../db/model/TelemetryQueueItem";
import {
  CURRENT_TELEMETRY_SCHEMA_VERSION,
  type QueuedTelemetry,
  type TelemetryAcknowledgement,
  type TelemetryDraft
} from "../domain/telemetry";
import type { DeviceIdentityPort, EventIdGeneratorPort } from "../ports/deviceIdentity";
import type { TelemetryQueuePort } from "../ports/telemetryQueue";

export class WatermelonTelemetryQueue implements TelemetryQueuePort {
  constructor(
    private readonly database: Database,
    private readonly identity: DeviceIdentityPort,
    private readonly eventIds: EventIdGeneratorPort
  ) {}

  async enqueue(draft: TelemetryDraft): Promise<QueuedTelemetry> {
    const deviceId = await this.identity.getOrCreateDeviceId();
    const eventId = this.eventIds.generate(deviceId, draft.occurredAt);
    let queued!: QueuedTelemetry;

    await this.database.write(async () => {
      const record = await this.database.get<TelemetryQueueItem>("telemetry_queue").create((item) => {
        item.vehicleId = draft.vehicleId;
        item.driverId = draft.driverId;
        item.eventId = eventId;
        item.schemaVersion = CURRENT_TELEMETRY_SCHEMA_VERSION;
        item.deviceId = deviceId;
        item.occurredAt = draft.occurredAt;
        item.latitude = draft.latitude;
        item.longitude = draft.longitude;
        item.speedKph = draft.speedKph;
        item.headingDegrees = draft.headingDegrees;
        item.ignitionOn = draft.ignitionOn;
        item.source = draft.source;
        item.metadata = JSON.stringify(draft.metadata);
        item.syncAttempts = 0;
        item.lastError = undefined;
        item.createdAt = Date.now();
      });
      queued = toDomain(record);
    });
    return queued;
  }

  async pending(limit: number): Promise<QueuedTelemetry[]> {
    const records = await this.database
      .get<TelemetryQueueItem>("telemetry_queue")
      .query(Q.sortBy("created_at", Q.asc), Q.take(limit))
      .fetch();
    const legacyRecords = records.filter((record) =>
      !record.eventId || !record.deviceId || !record.schemaVersion
    );
    if (legacyRecords.length > 0) {
      const deviceId = await this.identity.getOrCreateDeviceId();
      await this.database.write(async () => {
        await Promise.all(legacyRecords.map((record) => record.update((item) => {
          item.deviceId = deviceId;
          item.eventId = this.eventIds.generate(deviceId, item.occurredAt);
          item.schemaVersion = CURRENT_TELEMETRY_SCHEMA_VERSION;
        })));
      });
    }
    return records.map(toDomain);
  }

  async countPending(): Promise<number> {
    return this.database.get<TelemetryQueueItem>("telemetry_queue").query().fetchCount();
  }

  async applyAcknowledgements(acknowledgements: TelemetryAcknowledgement[]): Promise<void> {
    if (acknowledgements.length === 0) return;
    const byEventId = new Map(acknowledgements.map((item) => [item.eventId, item]));
    const records = await this.database
      .get<TelemetryQueueItem>("telemetry_queue")
      .query(Q.where("event_id", Q.oneOf([...byEventId.keys()])))
      .fetch();

    await this.database.write(async () => {
      await Promise.all(records.map(async (record) => {
        if (!record.eventId) return;
        const acknowledgement = byEventId.get(record.eventId);
        if (!acknowledgement) return;
        if (acknowledgement.status === "accepted") {
          await record.destroyPermanently();
          return;
        }
        await record.update((item) => {
          item.syncAttempts += 1;
          item.lastError = acknowledgement.error;
        });
      }));
    });
  }

  async recordTransportFailure(eventIds: string[], error: string): Promise<void> {
    if (eventIds.length === 0) return;
    const records = await this.database
      .get<TelemetryQueueItem>("telemetry_queue")
      .query(Q.where("event_id", Q.oneOf(eventIds)))
      .fetch();
    await this.database.write(async () => {
      await Promise.all(records.map((record) => record.update((item) => {
        item.syncAttempts += 1;
        item.lastError = error;
      })));
    });
  }
}

function toDomain(item: TelemetryQueueItem): QueuedTelemetry {
  if (!item.eventId || !item.deviceId || !item.schemaVersion) {
    throw new Error(`queued telemetry ${item.id} has no persistent identity`);
  }
  return {
    queueId: item.id,
    eventId: item.eventId,
    schemaVersion: CURRENT_TELEMETRY_SCHEMA_VERSION,
    deviceId: item.deviceId,
    vehicleId: item.vehicleId,
    driverId: item.driverId,
    occurredAt: item.occurredAt,
    latitude: item.latitude,
    longitude: item.longitude,
    speedKph: item.speedKph,
    headingDegrees: item.headingDegrees,
    ignitionOn: item.ignitionOn,
    source: item.source,
    metadata: JSON.parse(item.metadata || "{}") as Record<string, string>,
    syncAttempts: item.syncAttempts,
    lastError: item.lastError,
    createdAt: item.createdAt
  };
}
