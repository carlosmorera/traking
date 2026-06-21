import { appSchema, tableSchema } from "@nozbe/watermelondb";

export const schema = appSchema({
  version: 1,
  tables: [
    tableSchema({
      name: "telemetry_queue",
      columns: [
        { name: "vehicle_id", type: "string", isIndexed: true },
        { name: "occurred_at", type: "string", isIndexed: true },
        { name: "latitude", type: "number" },
        { name: "longitude", type: "number" },
        { name: "speed_kph", type: "number" },
        { name: "heading_degrees", type: "number" },
        { name: "ignition_on", type: "boolean" },
        { name: "source", type: "string" },
        { name: "metadata", type: "string" },
        { name: "sync_attempts", type: "number" },
        { name: "created_at", type: "number" }
      ]
    })
  ]
});
