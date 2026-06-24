const assert = require("node:assert/strict");
const test = require("node:test");

const {
  locationQuality
} = require("../../build/tests/domain/locationQuality.js");

test("classifies location accuracy for graceful delivery", () => {
  assert.equal(locationQuality(12), "precise");
  assert.equal(locationQuality(25), "precise");
  assert.equal(locationQuality(52), "approximate");
  assert.equal(locationQuality(100), "approximate");
  assert.equal(locationQuality(101), "unusable");
  assert.equal(locationQuality(null), "unusable");
});
