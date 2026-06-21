import { Database } from "@nozbe/watermelondb";
import SQLiteAdapter from "@nozbe/watermelondb/adapters/sqlite";
import { schema } from "./schema";
import { TelemetryQueueItem } from "./model/TelemetryQueueItem";
import { DeviceIdentity } from "./model/DeviceIdentity";
import { migrations } from "./migrations";

const adapter = new SQLiteAdapter({ schema, migrations });

export const database = new Database({
  adapter,
  modelClasses: [TelemetryQueueItem, DeviceIdentity]
});
