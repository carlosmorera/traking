import NetInfo from "@react-native-community/netinfo";
import type {
  ConnectivityPort,
  TelemetryTransportPort
} from "../ports/telemetryTransport";
import type {
  QueuedTelemetry,
  TelemetryAcknowledgement
} from "../domain/telemetry";
import { orderedTelemetryApiURLs } from "../domain/telemetryEndpoint";

type BulkResponse = {
  results: Array<{
    eventId?: string;
    status: "accepted" | "rejected";
    error?: string;
  }>;
};

export class FetchTelemetryTransport implements TelemetryTransportPort {
  private readonly apiURLs: string[];
  private activeApiURL?: string;

  constructor(
    apiURL: string | string[],
    private readonly timeoutMs = 10_000
  ) {
    this.apiURLs = Array.isArray(apiURL) ? apiURL : [apiURL];
  }

  async publishBatch(events: QueuedTelemetry[]): Promise<TelemetryAcknowledgement[]> {
    const errors: string[] = [];
    for (const apiURL of orderedTelemetryApiURLs(this.apiURLs, this.activeApiURL)) {
      try {
        const acknowledgements = await this.publishBatchTo(apiURL, events);
        this.activeApiURL = apiURL;
        return acknowledgements;
      } catch (error) {
        const message = error instanceof Error ? error.message : "unknown transport error";
        errors.push(`${apiURL}: ${message}`);
      }
    }

    throw new Error(`telemetry transport failed for all API endpoints: ${errors.join("; ")}`);
  }

  private async publishBatchTo(
    apiURL: string,
    events: QueuedTelemetry[]
  ): Promise<TelemetryAcknowledgement[]> {
    const controller = new AbortController();
    const timeout = setTimeout(() => controller.abort(), this.timeoutMs);
    let response: Response;
    try {
      response = await fetch(`${apiURL}/api/v1/telemetry/bulk`, {
        method: "POST",
        headers: { "content-type": "application/json" },
        body: JSON.stringify({ telemetry: events.map(toPayload) }),
        signal: controller.signal
      });
    } finally {
      clearTimeout(timeout);
    }
    if (!response.ok) {
      throw new Error(`telemetry transport returned HTTP ${response.status}`);
    }

    const body = await response.json() as BulkResponse;
    if (!Array.isArray(body.results)) {
      throw new Error("telemetry transport returned an invalid bulk response");
    }
    return body.results.map((result, index) => {
      const eventId = result.eventId ?? events[index]?.eventId;
      if (!eventId) {
        throw new Error("telemetry acknowledgement is missing eventId");
      }
      if (result.status === "accepted") {
        return { eventId, status: "accepted" };
      }
      const error = result.error ?? "telemetry_rejected";
      return {
        eventId,
        status: "rejected",
        error,
        retryable: isRetryable(error)
      };
    });
  }
}

export class NetInfoConnectivity implements ConnectivityPort {
  async isOnline(): Promise<boolean> {
    const network = await NetInfo.fetch();
    return isReachable(network.isConnected, network.isInternetReachable);
  }

  subscribe(listener: (online: boolean) => void): () => void {
    return NetInfo.addEventListener((network) => {
      listener(isReachable(network.isConnected, network.isInternetReachable));
    });
  }
}

function toPayload(event: QueuedTelemetry) {
  return {
    eventId: event.eventId,
    schemaVersion: event.schemaVersion,
    vehicleId: event.vehicleId,
    driverId: event.driverId,
    occurredAt: event.occurredAt,
    latitude: event.latitude,
    longitude: event.longitude,
    speedKph: event.speedKph,
    headingDegrees: event.headingDegrees,
    ignitionOn: event.ignitionOn,
    source: event.source,
    metadata: { ...event.metadata, deviceId: event.deviceId }
  };
}

function isRetryable(error: string): boolean {
  return [
    "dependency_unavailable",
    "dependency_timeout",
    "dependency_circuit_open",
    "request_canceled"
  ].includes(error);
}

function isReachable(
  isConnected: boolean | null,
  isInternetReachable: boolean | null
): boolean {
  return isConnected === true && isInternetReachable !== false;
}
