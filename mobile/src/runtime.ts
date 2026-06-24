import { Platform } from "react-native";
import { database } from "./db/database";
import {
  StableEventIdGenerator,
  WatermelonDeviceIdentity
} from "./adapters/deviceIdentity";
import { WatermelonTelemetryQueue } from "./adapters/telemetryQueue";
import {
  FetchTelemetryTransport,
  NetInfoConnectivity
} from "./adapters/telemetryTransport";
import { ExpoBackgroundLocationCapture } from "./adapters/backgroundLocation";
import { configureBackgroundLocationTask } from "./adapters/backgroundTask";
import { TelemetrySyncWorker } from "./services/syncWorker";
import { BackgroundTelemetryService } from "./services/backgroundTelemetry";
import { QueueingBackgroundTelemetryTask } from "./services/backgroundTelemetryTask";
import { telemetryApiURLsFromEnvironment } from "./domain/telemetryEndpoint";

const apiURLs = telemetryApiURLsFromEnvironment(
  process.env.EXPO_PUBLIC_TELEMETRY_API_URL,
  process.env.EXPO_PUBLIC_TELEMETRY_API_URLS
);
const vehicleId = process.env.EXPO_PUBLIC_VEHICLE_ID ?? "driver-device";
const identity = new WatermelonDeviceIdentity(database);

export const telemetryQueue = new WatermelonTelemetryQueue(
  database,
  identity,
  new StableEventIdGenerator()
);

export const telemetrySyncWorker = new TelemetrySyncWorker(
  telemetryQueue,
  new FetchTelemetryTransport(apiURLs),
  new NetInfoConnectivity()
);

const backgroundTask = new QueueingBackgroundTelemetryTask(
  telemetryQueue,
  telemetrySyncWorker,
  vehicleId
);

configureBackgroundLocationTask((samples) => backgroundTask.process(samples));

export const backgroundTelemetry = new BackgroundTelemetryService(
  new ExpoBackgroundLocationCapture(),
  Platform.OS === "ios"
    ? [
        "iOS puede suspender o espaciar actualizaciones según batería, movimiento y decisiones del sistema.",
        "La captura requiere una development build; Expo Go no ejecuta ubicación en segundo plano."
      ]
    : [
        "Android muestra una notificación persistente mientras el servicio de ubicación está activo.",
        "Fabricantes pueden restringir procesos en segundo plano mediante políticas de ahorro de batería."
      ]
);

export { vehicleId };
