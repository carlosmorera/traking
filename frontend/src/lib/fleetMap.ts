import type { TelemetryPoint } from "./types";

export type FleetMapFeatureProperties = {
  vehicleId: string;
  speedKph: number;
  state: "idle" | "moving";
  selected: boolean;
  actualLatitude: number;
  actualLongitude: number;
};

const overlapPrecision = 4;
const displacementDegrees = 0.00012;

// buildFleetFeatureCollection keeps one feature per vehicle. Vehicles sharing
// the same visible coordinate are placed around a small ring so operators can
// distinguish and select every row without changing the stored GPS values.
export function buildFleetFeatureCollection(
  vehicles: TelemetryPoint[],
  selectedVehicleId?: string
): GeoJSON.FeatureCollection<GeoJSON.Point, FleetMapFeatureProperties> {
  const groups = new Map<string, TelemetryPoint[]>();
  for (const vehicle of vehicles) {
    const key = [
      vehicle.latitude.toFixed(overlapPrecision),
      vehicle.longitude.toFixed(overlapPrecision)
    ].join(":");
    groups.set(key, [...(groups.get(key) ?? []), vehicle]);
  }

  return {
    type: "FeatureCollection",
    features: [...groups.values()].flatMap((group) =>
      group
        .sort((left, right) => left.vehicleId.localeCompare(right.vehicleId))
        .map((vehicle, index) => {
          const angle = group.length === 1 ? 0 : (2 * Math.PI * index) / group.length;
          const latitude = vehicle.latitude +
            (group.length === 1 ? 0 : Math.sin(angle) * displacementDegrees);
          const longitude = vehicle.longitude +
            (group.length === 1 ? 0 : Math.cos(angle) * displacementDegrees);
          return {
            type: "Feature" as const,
            id: vehicle.vehicleId,
            geometry: {
              type: "Point" as const,
              coordinates: [longitude, latitude]
            },
            properties: {
              vehicleId: vehicle.vehicleId,
              speedKph: vehicle.speedKph,
              state: vehicle.speedKph <= 1 ? "idle" as const : "moving" as const,
              selected: vehicle.vehicleId === selectedVehicleId,
              actualLatitude: vehicle.latitude,
              actualLongitude: vehicle.longitude
            }
          };
        })
    )
  };
}

export function featureForVehicle(
  collection: GeoJSON.FeatureCollection<GeoJSON.Point, FleetMapFeatureProperties>,
  vehicleId: string
) {
  return collection.features.find((feature) => feature.properties.vehicleId === vehicleId);
}
