import { field } from "@nozbe/watermelondb/decorators";
import { Model } from "@nozbe/watermelondb";

export class TelemetryQueueItem extends Model {
  static table = "telemetry_queue";

  @field("vehicle_id") vehicleId!: string;
  @field("driver_id") driverId?: string;
  @field("event_id") eventId?: string;
  @field("schema_version") schemaVersion?: number;
  @field("device_id") deviceId?: string;
  @field("occurred_at") occurredAt!: string;
  @field("latitude") latitude!: number;
  @field("longitude") longitude!: number;
  @field("speed_kph") speedKph!: number;
  @field("heading_degrees") headingDegrees!: number;
  @field("ignition_on") ignitionOn!: boolean;
  @field("source") source!: string;
  @field("metadata") metadata!: string;
  @field("sync_attempts") syncAttempts!: number;
  @field("last_error") lastError?: string;
  @field("created_at") createdAt!: number;
}
