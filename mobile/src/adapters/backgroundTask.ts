import type { LocationObject } from "expo-location";
import * as TaskManager from "expo-task-manager";
import type { BackgroundLocationSample } from "../ports/backgroundTelemetry";

export const BACKGROUND_LOCATION_TASK = "fleet-driver-background-location-v1";

type LocationTaskData = {
  locations?: LocationObject[];
};

type BackgroundTaskHandler = (samples: BackgroundLocationSample[]) => Promise<void>;

let handler: BackgroundTaskHandler | undefined;

export function configureBackgroundLocationTask(nextHandler: BackgroundTaskHandler): void {
  handler = nextHandler;
}

if (!TaskManager.isTaskDefined(BACKGROUND_LOCATION_TASK)) {
  TaskManager.defineTask<LocationTaskData>(
    BACKGROUND_LOCATION_TASK,
    async ({ data, error }) => {
      if (error) {
        throw new Error(`background_location_task_failed: ${error.message}`);
      }
      if (!handler || !data?.locations?.length) return;
      await handler(data.locations.map(toSample));
    }
  );
}

function toSample(location: LocationObject): BackgroundLocationSample {
  return {
    occurredAt: new Date(location.timestamp).toISOString(),
    latitude: location.coords.latitude,
    longitude: location.coords.longitude,
    speedKph: Math.max(0, (location.coords.speed ?? 0) * 3.6),
    headingDegrees: normalizeHeading(location.coords.heading),
    accuracyMeters: location.coords.accuracy ?? undefined
  };
}

function normalizeHeading(heading: number | null): number {
  if (heading == null || heading < 0) return 0;
  return Math.min(360, heading);
}
