export type TelemetryPoint = {
  eventId: string;
  schemaVersion: number;
  vehicleId: string;
  driverId?: string;
  occurredAt: string;
  latitude: number;
  longitude: number;
  speedKph: number;
  headingDegrees: number;
  ignitionOn: boolean;
  source: string;
  receivedAt: string;
  metadata: Record<string, string>;
};

export type FleetSnapshot = {
  vehicles: TelemetryPoint[];
};

export type StreamState = "connecting" | "open" | "reconnecting" | "closed" | "error";

export type FleetAlert = {
  id: string;
  type: "speeding" | "ignition_off";
  severity: "warning" | "critical";
  vehicleId: string;
  occurredAt: string;
  message: string;
  telemetryId: string;
};

export type AlertPolicy = {
  speedLimitKph: number;
};

export type StoppedVehicle = {
  vehicleId: string;
  driverId?: string;
  latitude: number;
  longitude: number;
  stoppedMinutes: number;
  lastMovementAt: string;
  lastSeenAt: string;
  criticalZone?: string;
};

export type AgentAnswer = {
  question: string;
  answer: string;
  intent: string;
  generatedAt: string;
  vehicles: StoppedVehicle[];
  analytics?: FleetAnalyticsSummary[];
  speeding?: SpeedingVehicle[];
  lowSpeed?: SpeedingVehicle[];
};

export type FleetAnalyticsSummary = {
  vehicleId: string;
  events: number;
  distanceMeters: number;
  stoppedSeconds: number;
  maxSpeedKph: number;
};

export type SpeedingVehicle = {
  vehicleId: string;
  driverId?: string;
  latitude: number;
  longitude: number;
  speedKph: number;
  occurredAt: string;
  eventId: string;
};
