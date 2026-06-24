#!/usr/bin/env bash

set -euo pipefail

backend_log="$(mktemp)"
frontend_log="$(mktemp)"
stream_output="$(mktemp)"
backend_pid=""
frontend_pid=""
stream_pid=""

cleanup() {
  if [[ -n "$stream_pid" ]]; then
    kill "$stream_pid" 2>/dev/null || true
    wait "$stream_pid" 2>/dev/null || true
  fi
  if [[ -n "$frontend_pid" ]]; then
    kill "$frontend_pid" 2>/dev/null || true
    wait "$frontend_pid" 2>/dev/null || true
  fi
  if [[ -n "$backend_pid" ]]; then
    kill "$backend_pid" 2>/dev/null || true
    wait "$backend_pid" 2>/dev/null || true
  fi
  docker compose down -v --remove-orphans >/dev/null 2>&1 || true
  rm -f "$backend_log" "$frontend_log" "$stream_output"
}
trap cleanup EXIT INT TERM

wait_for_process_url() {
  local name="$1"
  local url="$2"
  local pid="$3"
  local log_file="$4"

  for _ in $(seq 1 90); do
    if curl -fsS "$url" >/dev/null 2>&1; then
      return 0
    fi
    if ! kill -0 "$pid" 2>/dev/null; then
      cat "$log_file" >&2
      echo "$name stopped before becoming ready" >&2
      return 1
    fi
    sleep 1
  done

  cat "$log_file" >&2
  echo "$name did not become ready at $url" >&2
  return 1
}

docker compose up -d --wait timescaledb kafka
docker compose --profile tools run --rm migrate

if ! (
  cd frontend
  NEXT_PUBLIC_TELEMETRY_API_URL=http://localhost:8080 npm run build
) >"$frontend_log" 2>&1; then
  cat "$frontend_log" >&2
  exit 1
fi

(
  cd backend
  HTTP_ADDR=:8080 \
  POSTGRES_HOST=localhost \
  POSTGRES_PORT=5432 \
  POSTGRES_DB=fleet_monitoring \
  POSTGRES_USER=fleet \
  POSTGRES_PASSWORD=fleet \
  POSTGRES_SSLMODE=disable \
  KAFKA_BROKERS=localhost:9092 \
    go run ./cmd/telemetry-api
) >"$backend_log" 2>&1 &
backend_pid=$!

(
  cd frontend
  NEXT_PUBLIC_TELEMETRY_API_URL=http://localhost:8080 \
    npm run start -- --hostname 0.0.0.0
) >"$frontend_log" 2>&1 &
frontend_pid=$!

wait_for_process_url "backend" "http://localhost:8080/health/ready" "$backend_pid" "$backend_log"
wait_for_process_url "frontend" "http://localhost:3000" "$frontend_pid" "$frontend_log"

curl -sN http://localhost:8080/api/v1/telemetry/stream >"$stream_output" &
stream_pid=$!
for _ in $(seq 1 50); do
  grep -q ": connected" "$stream_output" && break
  sleep 0.1
done
grep -q ": connected" "$stream_output"

suffix="$(date +%s%N)"
vehicle_id="mobile-functional-${suffix}"
event_id="mobile-event-${suffix}"
occurred_at="$(date -u +%Y-%m-%dT%H:%M:%S.%NZ)"

response="$(
  curl -fsS -X POST http://localhost:8080/api/v1/telemetry/bulk \
    -H "content-type: application/json" \
    -d "{
      \"telemetry\": [{
        \"eventId\": \"${event_id}\",
        \"schemaVersion\": 1,
        \"vehicleId\": \"${vehicle_id}\",
        \"driverId\": \"driver-functional\",
        \"occurredAt\": \"${occurred_at}\",
        \"latitude\": 4.6501,
        \"longitude\": -74.0801,
        \"speedKph\": 96,
        \"headingDegrees\": 180,
        \"ignitionOn\": true,
        \"source\": \"driver-mobile-functional\",
        \"metadata\": {
          \"deviceId\": \"functional-device\",
          \"offlineRecovered\": \"true\"
        }
      }]
    }"
)"

jq -e --arg event_id "$event_id" \
  '.results == [{eventId:$event_id,schemaVersion:1,status:"accepted"}]' \
  <<<"$response" >/dev/null

for _ in $(seq 1 100); do
  if grep -q "id: telemetry:${event_id}" "$stream_output" &&
    grep -q "id: alert:${event_id}:speeding" "$stream_output"; then
    break
  fi
  sleep 0.1
done

grep -q "id: telemetry:${event_id}" "$stream_output"
grep -q "id: alert:${event_id}:speeding" "$stream_output"

snapshot="$(
  curl -fsS "http://localhost:8080/api/v1/vehicles/latest?limit=1000"
)"
jq -e --arg vehicle_id "$vehicle_id" --arg event_id "$event_id" \
  '.vehicles[] | select(.vehicleId == $vehicle_id and .eventId == $event_id and .source == "driver-mobile-functional")' \
  <<<"$snapshot" >/dev/null

curl -fsS http://localhost:3000 | grep -q "Monitoreo corporativo"

echo "functional passed: mobile bulk -> Kafka -> TimescaleDB -> SSE telemetry/alert -> web portal"
