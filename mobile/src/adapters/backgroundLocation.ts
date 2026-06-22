import { Platform } from "react-native";
import * as Location from "expo-location";
import * as TaskManager from "expo-task-manager";
import type { BackgroundLocationCapturePort } from "../ports/backgroundTelemetry";
import { BACKGROUND_LOCATION_TASK } from "./backgroundTask";

export class ExpoBackgroundLocationCapture implements BackgroundLocationCapturePort {
  async start(): Promise<void> {
    if (!await TaskManager.isAvailableAsync()) {
      throw new Error("background_tasks_unavailable_use_development_build");
    }

    const foreground = await Location.requestForegroundPermissionsAsync();
    if (foreground.status !== Location.PermissionStatus.GRANTED) {
      throw new Error("foreground_location_permission_denied");
    }

    const background = await Location.requestBackgroundPermissionsAsync();
    if (background.status !== Location.PermissionStatus.GRANTED) {
      throw new Error("background_location_permission_denied");
    }

    if (await this.isStarted()) return;
    await Location.startLocationUpdatesAsync(BACKGROUND_LOCATION_TASK, {
      accuracy: Location.Accuracy.Balanced,
      distanceInterval: 25,
      timeInterval: 15_000,
      deferredUpdatesDistance: 100,
      deferredUpdatesInterval: 60_000,
      activityType: Location.ActivityType.AutomotiveNavigation,
      pausesUpdatesAutomatically: false,
      showsBackgroundLocationIndicator: true,
      foregroundService: Platform.OS === "android" ? {
        notificationTitle: "Fleet Driver activo",
        notificationBody: "Registrando la ubicación para monitoreo de flota.",
        notificationColor: "#2563EB",
        killServiceOnDestroy: false
      } : undefined
    });
  }

  async stop(): Promise<void> {
    if (await this.isStarted()) {
      await Location.stopLocationUpdatesAsync(BACKGROUND_LOCATION_TASK);
    }
  }

  async isStarted(): Promise<boolean> {
    return Location.hasStartedLocationUpdatesAsync(BACKGROUND_LOCATION_TASK);
  }
}
