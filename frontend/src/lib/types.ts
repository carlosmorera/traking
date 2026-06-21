export type TelemetryPoint = {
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

export type StreamState = "connecting" | "open" | "closed" | "error";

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
};
