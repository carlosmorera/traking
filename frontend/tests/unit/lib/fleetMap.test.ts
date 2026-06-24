import { describe, expect, it } from "vitest";
import { buildFleetFeatureCollection, featureForVehicle } from "../../../src/lib/fleetMap";
import type { TelemetryPoint } from "../../../src/lib/types";

function point(vehicleId: string, latitude = 4.62, longitude = -74.08): TelemetryPoint {
  return {
    eventId: `evt-${vehicleId}`,
    schemaVersion: 1,
    vehicleId,
    occurredAt: "2026-06-23T12:00:00Z",
    latitude,
    longitude,
    speedKph: 10,
    headingDegrees: 90,
    ignitionOn: true,
    source: "test",
    receivedAt: "2026-06-23T12:00:00Z",
    metadata: {}
  };
}

describe("fleet map features", () => {
  it("creates one distinguishable feature for every colocated vehicle", () => {
    const vehicles = [point("veh-1"), point("veh-2"), point("veh-3")];
    const collection = buildFleetFeatureCollection(vehicles);
    const coordinates = new Set(
      collection.features.map((feature) => feature.geometry.coordinates.join(","))
    );

    expect(collection.features).toHaveLength(vehicles.length);
    expect(coordinates.size).toBe(vehicles.length);
  });

  it("marks and locates the selected vehicle", () => {
    const collection = buildFleetFeatureCollection(
      [point("veh-1"), point("veh-2")],
      "veh-2"
    );

    expect(featureForVehicle(collection, "veh-2")?.properties.selected).toBe(true);
    expect(featureForVehicle(collection, "veh-1")?.properties.selected).toBe(false);
  });
});
