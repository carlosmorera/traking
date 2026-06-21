import {
  addColumns,
  createTable,
  schemaMigrations
} from "@nozbe/watermelondb/Schema/migrations";

export const migrations = schemaMigrations({
  migrations: [
    {
      toVersion: 2,
      steps: [
        addColumns({
          table: "telemetry_queue",
          columns: [
            { name: "driver_id", type: "string", isOptional: true },
            { name: "event_id", type: "string", isOptional: true, isIndexed: true },
            { name: "schema_version", type: "number", isOptional: true },
            { name: "device_id", type: "string", isOptional: true, isIndexed: true },
            { name: "last_error", type: "string", isOptional: true }
          ]
        }),
        createTable({
          name: "device_identity",
          columns: [
            { name: "device_id", type: "string", isIndexed: true },
            { name: "created_at", type: "number" }
          ]
        })
      ]
    }
  ]
});
