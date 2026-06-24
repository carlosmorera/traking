const assert = require("node:assert/strict");
const test = require("node:test");

const { TelemetrySyncWorker } = require("../../build/tests/services/syncWorker.js");

function telemetry(eventId) {
  return {
    queueId: eventId,
    eventId,
    schemaVersion: 1,
    deviceId: "device-test",
    vehicleId: "vehicle-test",
    occurredAt: new Date().toISOString(),
    latitude: 4.65,
    longitude: -74.08,
    speedKph: 10,
    headingDegrees: 90,
    ignitionOn: true,
    source: "mobile-test",
    metadata: {},
    syncAttempts: 0,
    createdAt: Date.now()
  };
}

class QueueStub {
  constructor(items) {
    this.items = items;
    this.failures = [];
  }

  async pending(limit) {
    return this.items.slice(0, limit);
  }

  async countPending() {
    return this.items.length;
  }

  async applyAcknowledgements(acknowledgements) {
    const accepted = new Set(
      acknowledgements
        .filter((item) => item.status === "accepted")
        .map((item) => item.eventId)
    );
    this.items = this.items.filter((item) => !accepted.has(item.eventId));
  }

  async recordTransportFailure(eventIds, error) {
    this.failures.push({ eventIds, error });
  }
}

class ConnectivityStub {
  constructor(online) {
    this.online = online;
    this.listeners = new Set();
  }

  async isOnline() {
    return this.online;
  }

  subscribe(listener) {
    this.listeners.add(listener);
    listener(this.online);
    return () => this.listeners.delete(listener);
  }

  emit(online) {
    this.online = online;
    for (const listener of this.listeners) listener(online);
  }
}

async function waitFor(assertion, timeoutMs = 1000) {
  const deadline = Date.now() + timeoutMs;
  while (Date.now() < deadline) {
    try {
      assertion();
      return;
    } catch {
      await new Promise((resolve) => setTimeout(resolve, 10));
    }
  }
  assertion();
}

test("keeps telemetry durable while offline", async () => {
  const queue = new QueueStub([telemetry("evt-offline")]);
  const connectivity = new ConnectivityStub(false);
  let publishCalls = 0;
  const worker = new TelemetrySyncWorker(
    queue,
    { publishBatch: async () => { publishCalls += 1; return []; } },
    connectivity
  );

  await worker.flushOnce();

  assert.equal(publishCalls, 0);
  assert.equal(await queue.countPending(), 1);
});

test("synchronizes immediately when connectivity returns", async () => {
  const queue = new QueueStub([telemetry("evt-reconnect")]);
  const connectivity = new ConnectivityStub(false);
  let publishCalls = 0;
  const worker = new TelemetrySyncWorker(
    queue,
    {
      publishBatch: async (items) => {
        publishCalls += 1;
        return items.map((item) => ({ eventId: item.eventId, status: "accepted" }));
      }
    },
    connectivity
  );

  const stop = worker.start(() => undefined);
  try {
    connectivity.emit(true);
    await waitFor(() => assert.equal(publishCalls, 1));
    await waitFor(() => assert.equal(queue.items.length, 0));
  } finally {
    stop();
  }

  assert.equal(connectivity.listeners.size, 0);
});

test("drains all pending telemetry in consecutive batches after reconnecting", async () => {
  const queue = new QueueStub(
    Array.from({ length: 235 }, (_, index) => telemetry(`evt-drain-${index}`))
  );
  const connectivity = new ConnectivityStub(true);
  const batchSizes = [];
  const observedCounts = [];
  const worker = new TelemetrySyncWorker(
    queue,
    {
      publishBatch: async (items) => {
        batchSizes.push(items.length);
        return items.map((item) => ({ eventId: item.eventId, status: "accepted" }));
      }
    },
    connectivity
  );

  await worker.flushOnce((count) => observedCounts.push(count));

  assert.deepEqual(batchSizes, [100, 100, 35]);
  assert.equal(await queue.countPending(), 0);
  assert.equal(observedCounts.at(-1), 0);
});

test("stops draining when a transport failure leaves the current batch pending", async () => {
  const queue = new QueueStub(
    Array.from({ length: 235 }, (_, index) => telemetry(`evt-failure-${index}`))
  );
  const connectivity = new ConnectivityStub(true);
  let publishCalls = 0;
  const worker = new TelemetrySyncWorker(
    queue,
    {
      publishBatch: async (items) => {
        publishCalls += 1;
        if (publishCalls === 2) throw new Error("network unavailable");
        return items.map((item) => ({ eventId: item.eventId, status: "accepted" }));
      }
    },
    connectivity
  );

  await worker.flushOnce();

  assert.equal(publishCalls, 2);
  assert.equal(await queue.countPending(), 135);
  assert.deepEqual(queue.failures, [{
    eventIds: Array.from({ length: 100 }, (_, index) => `evt-failure-${index + 100}`),
    error: "network unavailable"
  }]);
});

test("retains rejected events and records transport failures", async () => {
  const accepted = telemetry("evt-accepted");
  const rejected = telemetry("evt-rejected");
  const queue = new QueueStub([accepted, rejected]);
  const connectivity = new ConnectivityStub(true);
  const worker = new TelemetrySyncWorker(
    queue,
    {
      publishBatch: async () => [
        { eventId: accepted.eventId, status: "accepted" },
        {
          eventId: rejected.eventId,
          status: "rejected",
          error: "invalid_vehicle_id",
          retryable: false
        }
      ]
    },
    connectivity
  );

  await worker.flushOnce();
  assert.deepEqual(queue.items.map((item) => item.eventId), [rejected.eventId]);

  const failingWorker = new TelemetrySyncWorker(
    queue,
    { publishBatch: async () => { throw new Error("network unavailable"); } },
    connectivity
  );
  await failingWorker.flushOnce();

  assert.deepEqual(queue.failures, [{
    eventIds: [rejected.eventId],
    error: "network unavailable"
  }]);
});
