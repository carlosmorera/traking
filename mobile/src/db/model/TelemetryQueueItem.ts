import { field } from "@nozbe/watermelondb/decorators";
import { Model } from "@nozbe/watermelondb";

export class TelemetryQueueItem extends Model {
  static table = "telemetry_queue";

  @field("vehicle_id") vehicleId!: string;
  @field("occurred_at") occurredAt!: string;
  @field("latitude") latitude!: number;
  @field("longitude") longitude!: number;
  @field("speed_kph") speedKph!: number;
  @field("heading_degrees") headingDegrees!: number;
  @field("ignition_on") ignitionOn!: boolean;
  @field("source") source!: string;
  @field("metadata") metadata!: string;
  @field("sync_attempts") syncAttempts!: number;
  @field("created_at") createdAt!: number;
}
