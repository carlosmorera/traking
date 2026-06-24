import { describe, expect, it } from "vitest";
import type { FleetAlert, TelemetryPoint } from "../../../src/lib/types";
import { initialTelemetryState, telemetryReducer } from "../../../src/hooks/useTelemetryStream";

function point(vehicleId: string, occurredAt: string): TelemetryPoint {
  return {
    eventId: `${vehicleId}-${occurredAt}`,
    schemaVersion: 1,
    vehicleId,
    occurredAt,
    latitude: 4.62,
    longitude: -74.08,
    speedKph: 10,
    headingDegrees: 90,
    ignitionOn: true,
    source: "test",
    receivedAt: occurredAt,
    metadata: {}
  };
}

describe("telemetryReducer", () => {
  it("does not let a late snapshot replace newer SSE telemetry", () => {
    const newer = point("veh-1", "2026-06-21T02:00:00Z");
    const older = point("veh-1", "2026-06-21T01:00:00Z");
    const liveState = telemetryReducer(initialTelemetryState, { type: "telemetry", point: newer });
    const hydrated = telemetryReducer(liveState, { type: "snapshot", points: [older] });

    expect(hydrated.points["veh-1"].eventId).toBe(newer.eventId);
  });

  it("preserves data while reconnecting", () => {
    const current = telemetryReducer(initialTelemetryState, {
      type: "telemetry",
      point: point("veh-1", "2026-06-21T02:00:00Z")
    });
    const reconnecting = telemetryReducer(current, { type: "status", status: "reconnecting" });

    expect(reconnecting.status).toBe("reconnecting");
    expect(reconnecting.points["veh-1"]).toBeDefined();
  });

  it("deduplicates alerts by id", () => {
    const alert: FleetAlert = {
      id: "evt-1:speeding",
      type: "speeding",
      severity: "critical",
      vehicleId: "veh-1",
      occurredAt: "2026-06-21T02:00:00Z",
      message: "Exceso de velocidad",
      telemetryId: "evt-1"
    };
    const once = telemetryReducer(initialTelemetryState, { type: "alert", alert });
    const twice = telemetryReducer(once, { type: "alert", alert });

    expect(Object.keys(twice.alerts)).toHaveLength(1);
  });
});
