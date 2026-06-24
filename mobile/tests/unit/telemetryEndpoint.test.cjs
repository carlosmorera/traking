const assert = require("node:assert/strict");
const test = require("node:test");

const {
  normalizeTelemetryApiURLs,
  orderedTelemetryApiURLs,
  telemetryApiURLsFromEnvironment
} = require("../../build/tests/domain/telemetryEndpoint.js");

test("builds telemetry API candidates from primary and comma-separated environment values", () => {
  assert.deepEqual(
    telemetryApiURLsFromEnvironment(
      "http://localhost:8080/",
      " http://192.168.1.10:8080, http://localhost:8080, ,http://fleet.local:8080/ "
    ),
    [
      "http://192.168.1.10:8080",
      "http://localhost:8080",
      "http://fleet.local:8080"
    ]
  );
});

test("falls back to localhost when no telemetry API endpoint is configured", () => {
  assert.deepEqual(normalizeTelemetryApiURLs([undefined, "", "   "]), [
    "http://localhost:8080"
  ]);
});

test("prioritizes the last successful telemetry API endpoint", () => {
  assert.deepEqual(
    orderedTelemetryApiURLs([
      "http://localhost:8080",
      "http://192.168.1.10:8080",
      "http://fleet.local:8080"
    ], "http://192.168.1.10:8080"),
    [
      "http://192.168.1.10:8080",
      "http://localhost:8080",
      "http://fleet.local:8080"
    ]
  );
});
