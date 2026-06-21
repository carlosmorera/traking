import { field } from "@nozbe/watermelondb/decorators";
import { Model } from "@nozbe/watermelondb";

export class DeviceIdentity extends Model {
  static table = "device_identity";

  @field("device_id") deviceId!: string;
  @field("created_at") createdAt!: number;
}
