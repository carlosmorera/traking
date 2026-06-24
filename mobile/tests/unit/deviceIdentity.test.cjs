const assert = require("node:assert/strict");
const test = require("node:test");

const {
  StableEventIdGenerator
} = require("../../build/tests/adapters/deviceIdentity.js");

test("generates the same event id for retries of the same device sample", () => {
  const generator = new StableEventIdGenerator();
  const first = generator.generate("device-physical", "2026-06-23T03:04:51.511Z");
  const retry = generator.generate("device-physical", "2026-06-23T03:04:51.511Z");
  const nextSample = generator.generate("device-physical", "2026-06-23T03:04:52.511Z");

  assert.equal(first, retry);
  assert.notEqual(first, nextSample);
  assert.match(first, /^evt-[a-z0-9]+$/);
});
