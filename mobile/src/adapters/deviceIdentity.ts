import type { Database } from "@nozbe/watermelondb";
import type { DeviceIdentityPort, EventIdGeneratorPort } from "../ports/deviceIdentity";
import type { DeviceIdentity } from "../db/model/DeviceIdentity";

export class WatermelonDeviceIdentity implements DeviceIdentityPort {
  private pending?: Promise<string>;

  constructor(private readonly database: Database) {}

  async getOrCreateDeviceId(): Promise<string> {
    if (!this.pending) {
      this.pending = this.loadOrCreate().catch((error: unknown) => {
        this.pending = undefined;
        throw error;
      });
    }
    return this.pending;
  }

  private async loadOrCreate(): Promise<string> {
    const collection = this.database.get<DeviceIdentity>("device_identity");
    const existing = await collection.query().fetch();
    if (existing[0]) {
      return existing[0].deviceId;
    }

    const deviceId = createIdentifier("device");
    await this.database.write(async () => {
      await collection.create((record) => {
        record.deviceId = deviceId;
        record.createdAt = Date.now();
      });
    });
    return deviceId;
  }
}

export class StableEventIdGenerator implements EventIdGeneratorPort {
  generate(deviceId: string, occurredAt: string): string {
    return `evt-${hashIdentifier(`${deviceId}|${occurredAt}`)}`;
  }
}

function createIdentifier(seed: string): string {
  const entropy = `${seed}|${Date.now()}|${Math.random()}`;
  return `${seed.split("-")[0]}-${Date.now().toString(36)}-${hashIdentifier(entropy)}`;
}

function hashIdentifier(value: string): string {
  let hash = 2166136261;
  for (let index = 0; index < value.length; index += 1) {
    hash ^= value.charCodeAt(index);
    hash = Math.imul(hash, 16777619);
  }
  return (hash >>> 0).toString(36);
}
