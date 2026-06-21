export interface DeviceIdentityPort {
  /**
   * Returns one installation identifier across application restarts so queued
   * events retain their producer identity until the app is reinstalled.
   */
  getOrCreateDeviceId(): Promise<string>;
}

export interface EventIdGeneratorPort {
  /**
   * Generates the identifier once, before local persistence. Synchronization
   * retries must reuse the stored value instead of invoking this method again.
   */
  generate(deviceId: string, occurredAt: string): string;
}
