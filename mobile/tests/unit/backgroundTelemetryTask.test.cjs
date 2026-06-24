const assert = require("node:assert/strict");
const test = require("node:test");

const {
  QueueingBackgroundTelemetryTask
} = require("../../build/tests/services/backgroundTelemetryTask.js");

test("queues precise and approximate fixes while discarding unusable samples", async () => {
  const queued = [];
  let flushes = 0;
  const task = new QueueingBackgroundTelemetryTask(
    { enqueue: async (draft) => { queued.push(draft); } },
    { flushOnce: async () => { flushes += 1; } },
    "vehicle-gps"
  );

  await task.process([
    {
      occurredAt: "2026-06-23T12:00:00Z",
      latitude: 4.7,
      longitude: -74,
      speedKph: 0,
      headingDegrees: 0,
      accuracyMeters: 140
    },
    {
      occurredAt: "2026-06-23T12:00:03Z",
      latitude: 4.70005,
      longitude: -74.00005,
      speedKph: 5,
      headingDegrees: 30,
      accuracyMeters: 40
    },
    {
      occurredAt: "2026-06-23T12:00:05Z",
      latitude: 4.7001,
      longitude: -74.0001,
      speedKph: 10,
      headingDegrees: 45,
      accuracyMeters: 12
    }
  ]);

  assert.equal(queued.length, 2);
  assert.equal(queued[0].metadata.locationQuality, "approximate");
  assert.equal(queued[1].metadata.locationQuality, "precise");
  assert.equal(flushes, 1);
});
