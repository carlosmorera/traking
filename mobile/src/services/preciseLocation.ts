import * as Location from "expo-location";
import { locationQuality } from "../domain/locationQuality";

const TARGET_ACCURACY_METERS = 25;
const FIX_TIMEOUT_MS = 30_000;

export async function getPreciseLocation(): Promise<Location.LocationObject> {
  return new Promise((resolve, reject) => {
    let subscription: Location.LocationSubscription | undefined;
    let best: Location.LocationObject | undefined;
    let settled = false;

    const finish = (location?: Location.LocationObject, error?: Error) => {
      if (settled) return;
      settled = true;
      clearTimeout(timeout);
      subscription?.remove();
      if (location) {
        resolve(location);
        return;
      }
      reject(error ?? new Error("gps_precision_unavailable"));
    };

    const timeout = setTimeout(() => {
      if (best && isDeliverable(best)) {
        finish(best);
        return;
      }
      const accuracy = best ? formatAccuracy(best) : "unknown";
      finish(undefined, new Error(`GPS no utilizable (${accuracy} m); intenta al aire libre`));
    }, FIX_TIMEOUT_MS);

    void Location.watchPositionAsync({
      accuracy: Location.Accuracy.BestForNavigation,
      distanceInterval: 0,
      timeInterval: 1_000,
      mayShowUserSettingsDialog: true
    }, (location) => {
      if (!best || isMoreAccurate(location, best)) {
        best = location;
      }
      if (isAccurateEnough(location)) {
        finish(location);
      }
    }).then((nextSubscription) => {
      subscription = nextSubscription;
      if (settled) subscription.remove();
    }).catch((error: unknown) => {
      finish(undefined, error instanceof Error
        ? error
        : new Error("No fue posible iniciar el GPS de alta precision"));
    });
  });
}

export function isAccurateEnough(location: Location.LocationObject): boolean {
  const accuracy = location.coords.accuracy;
  return accuracy != null && accuracy <= TARGET_ACCURACY_METERS;
}

function isDeliverable(location: Location.LocationObject): boolean {
  return locationQuality(location.coords.accuracy) !== "unusable";
}

function isMoreAccurate(
  candidate: Location.LocationObject,
  current: Location.LocationObject
): boolean {
  return (candidate.coords.accuracy ?? Number.POSITIVE_INFINITY) <
    (current.coords.accuracy ?? Number.POSITIVE_INFINITY);
}

function formatAccuracy(location: Location.LocationObject): string {
  return location.coords.accuracy == null
    ? "unknown"
    : Math.round(location.coords.accuracy).toString();
}
