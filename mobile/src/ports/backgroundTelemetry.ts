export type BackgroundTelemetryStatus = {
  captureEnabled: boolean;
  platformLimitations: string[];
};

/**
 * Coordinates background location capture without exposing Expo TaskManager or
 * operating-system APIs to the application layer.
 */
export interface BackgroundTelemetryUseCase {
  enable(): Promise<BackgroundTelemetryStatus>;
  disable(): Promise<BackgroundTelemetryStatus>;
  status(): Promise<BackgroundTelemetryStatus>;
}

/**
 * Starts and stops the native location task. Implementations own permission
 * handling and platform-specific foreground-service configuration.
 */
export interface BackgroundLocationCapturePort {
  start(): Promise<void>;
  stop(): Promise<void>;
  isStarted(): Promise<boolean>;
}

/**
 * Processes a wake-up delivered by the operating system by durably queueing
 * every location before attempting a bounded bulk synchronization.
 */
export interface BackgroundTelemetryTaskPort {
  process(samples: BackgroundLocationSample[]): Promise<void>;
}

export type BackgroundLocationSample = {
  occurredAt: string;
  latitude: number;
  longitude: number;
  speedKph: number;
  headingDegrees: number;
  accuracyMeters?: number;
};
