import { appSchema, tableSchema } from "@nozbe/watermelondb";

export const schema = appSchema({
  version: 2,
  tables: [
    tableSchema({
      name: "telemetry_queue",
      columns: [
        { name: "vehicle_id", type: "string", isIndexed: true },
        { name: "driver_id", type: "string", isOptional: true },
        { name: "event_id", type: "string", isOptional: true, isIndexed: true },
        { name: "schema_version", type: "number", isOptional: true },
        { name: "device_id", type: "string", isOptional: true, isIndexed: true },
        { name: "occurred_at", type: "string", isIndexed: true },
        { name: "latitude", type: "number" },
        { name: "longitude", type: "number" },
        { name: "speed_kph", type: "number" },
        { name: "heading_degrees", type: "number" },
        { name: "ignition_on", type: "boolean" },
        { name: "source", type: "string" },
        { name: "metadata", type: "string" },
        { name: "sync_attempts", type: "number" },
        { name: "last_error", type: "string", isOptional: true },
        { name: "created_at", type: "number" }
      ]
    }),
    tableSchema({
      name: "device_identity",
      columns: [
        { name: "device_id", type: "string", isIndexed: true },
        { name: "created_at", type: "number" }
      ]
    })
  ]
});
