import http from "k6/http";
import { check, sleep } from "k6";
import { Rate } from "k6/metrics";
import { Counter } from "k6/metrics";
import { expectedStatuses } from "k6/http";

export const options = {
  scenarios: {
    vehicles: {
      executor: "constant-vus",
      vus: Number(__ENV.VEHICLES || 200),
      duration: __ENV.DURATION || "2m"
    }
  },
  thresholds: {
    http_req_failed: ["rate<0.01"],
    http_req_duration: ["p(95)<750"],
    unexpected_failures: ["rate<0.01"]
  }
};

const apiURL = __ENV.API_URL || "http://localhost:8080";
const runId = __ENV.RUN_ID || `run-${Date.now()}`;
const unexpectedFailures = new Rate("unexpected_failures");
const uniqueValidEvents = new Counter("unique_valid_events");
const duplicateRequests = new Counter("duplicate_requests");
const injectedErrors = new Counter("injected_errors");
let previousValidPayload;

export default function () {
  const vehicleId = `veh-${String(__VU).padStart(4, "0")}`;
  const injectError = Math.random() < 0.05;
  const duplicate = !injectError && previousValidPayload && Math.random() < 0.10;
  let payload = injectError
    ? { eventId: `invalid-${__VU}-${__ITER}`, schemaVersion: 1, vehicleId: "", occurredAt: new Date().toISOString() }
    : {
        eventId: `${vehicleId}-${Date.now()}-${__ITER}`,
        schemaVersion: 1,
        vehicleId,
        driverId: `drv-${__VU}`,
        occurredAt: new Date().toISOString(),
        latitude: 4.58 + Math.random() * 0.18,
        longitude: -74.16 + Math.random() * 0.12,
        speedKph: Math.random() < 0.18 ? 0 : Math.random() * 80,
        headingDegrees: Math.random() * 360,
        ignitionOn: true,
        source: "k6-chaos",
        metadata: { duplicate: String(duplicate), injectedError: String(injectError) }
      };
  if (duplicate) {
    payload = previousValidPayload;
    duplicateRequests.add(1);
  } else if (!injectError) {
    payload.metadata.runId = runId;
    previousValidPayload = payload;
    uniqueValidEvents.add(1);
  } else {
    injectedErrors.add(1);
  }

  const response = http.post(`${apiURL}/api/v1/telemetry`, JSON.stringify(payload), {
    headers: { "content-type": "application/json" },
    responseCallback: expectedStatuses(202, 400)
  });

  const expectedStatus = injectError ? response.status === 400 : response.status === 202;
  unexpectedFailures.add(!expectedStatus);
  check(response, { "received expected status": () => expectedStatus });
  sleep(1);
}
