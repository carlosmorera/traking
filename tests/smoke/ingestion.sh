#!/usr/bin/env bash

set -euo pipefail

api_url="${API_URL:-http://localhost:8080}"
suffix="$(date +%s%N)"
event_id="evt-smoke-${suffix}"
vehicle_id="veh-smoke-${suffix}"
occurred_at="$(date -u +%Y-%m-%dT%H:%M:%S.%NZ)"
stream_output="$(mktemp)"
payload="$(
  printf '{"eventId":"%s","schemaVersion":1,"vehicleId":"%s","occurredAt":"%s","latitude":4.62,"longitude":-74.08,"speedKph":22,"headingDegrees":90,"ignitionOn":true,"source":"automated-smoke","metadata":{}}' \
    "$event_id" "$vehicle_id" "$occurred_at"
)"

cleanup() {
  if [[ -n "${stream_pid:-}" ]]; then
    kill "$stream_pid" 2>/dev/null || true
  fi
  rm -f "$stream_output"
}
trap cleanup EXIT

curl -fsS "${api_url}/healthz" >/dev/null

curl -sN "${api_url}/api/v1/telemetry/stream" >"$stream_output" &
stream_pid=$!

for _ in $(seq 1 50); do
  if grep -q ": connected" "$stream_output"; then
    break
  fi
  sleep 0.1
done
if ! grep -q ": connected" "$stream_output"; then
  echo "SSE stream did not connect" >&2
  exit 1
fi

for _ in 1 2; do
  response="$(
    curl -fsS -X POST "${api_url}/api/v1/telemetry" \
      -H "content-type: application/json" \
      -d "$payload"
  )"
  if [[ "$response" != *"\"eventId\":\"${event_id}\""* ]]; then
    echo "unexpected ingestion response: $response" >&2
    exit 1
  fi
done

for _ in $(seq 1 100); do
  if grep -q "id: telemetry:${event_id}" "$stream_output"; then
    break
  fi
  sleep 0.1
done
kill "$stream_pid" 2>/dev/null || true
wait "$stream_pid" 2>/dev/null || true
stream_pid=""

sse_count="$(grep -c "id: telemetry:${event_id}" "$stream_output" || true)"
if [[ "$sse_count" != "1" ]]; then
  echo "expected one SSE event, got ${sse_count}" >&2
  exit 1
fi

database_counts=""
for _ in $(seq 1 50); do
  database_counts="$(
    docker compose exec -T timescaledb psql -U fleet -d fleet_monitoring -Atc \
      "SELECT (SELECT count(*) FROM vehicle_telemetry WHERE event_id = '${event_id}'), (SELECT count(*) FROM telemetry_event_dedup WHERE event_id = '${event_id}');"
  )"
  if [[ "$database_counts" == "1|1" ]]; then
    break
  fi
  sleep 0.1
done
if [[ "$database_counts" != "1|1" ]]; then
  echo "expected telemetry and dedup counts 1|1, got ${database_counts}" >&2
  exit 1
fi

echo "smoke passed: HTTP -> Kafka -> TimescaleDB -> SSE, duplicate suppressed"
