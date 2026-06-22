import type {
  BackgroundLocationCapturePort,
  BackgroundTelemetryStatus,
  BackgroundTelemetryUseCase
} from "../ports/backgroundTelemetry";

export class BackgroundTelemetryService implements BackgroundTelemetryUseCase {
  constructor(
    private readonly capture: BackgroundLocationCapturePort,
    private readonly limitations: string[]
  ) {}

  async enable(): Promise<BackgroundTelemetryStatus> {
    await this.capture.start();
    return this.status();
  }

  async disable(): Promise<BackgroundTelemetryStatus> {
    await this.capture.stop();
    return this.status();
  }

  async status(): Promise<BackgroundTelemetryStatus> {
    return {
      captureEnabled: await this.capture.isStarted(),
      platformLimitations: this.limitations
    };
  }
}
