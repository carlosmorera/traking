#!/usr/bin/env bash

set -euo pipefail

backend_log="$(mktemp)"
frontend_log="$(mktemp)"
stream_output="$(mktemp)"
mobile_queue="$(mktemp)"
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
  rm -f "$backend_log" "$frontend_log" "$stream_output" "$mobile_queue"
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

post_bulk() {
  local payload="$1"
  curl -fsS -X POST http://localhost:8080/api/v1/telemetry/bulk \
    -H "content-type: application/json" \
    --data-binary "$payload"
}

wait_for_sse_id() {
  local event_id="$1"
  for _ in $(seq 1 100); do
    grep -q "id: ${event_id}" "$stream_output" && return 0
    sleep 0.1
  done
  echo "SSE event not received: ${event_id}" >&2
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
vehicle_id="mobile-realtime-${suffix}"
device_id="device-realtime-${suffix}"
base_epoch="$(date +%s)"

point() {
  local sequence="$1"
  local latitude="$2"
  local longitude="$3"
  local speed="$4"
  local ignition="$5"
  local phase="$6"
  local timestamp
  timestamp="$(date -u -d "@$((base_epoch - 30 + sequence * 4))" +%Y-%m-%dT%H:%M:%SZ)"
  jq -n \
    --arg event_id "${vehicle_id}-evt-${sequence}" \
    --arg vehicle_id "$vehicle_id" \
    --arg device_id "$device_id" \
    --arg timestamp "$timestamp" \
    --arg phase "$phase" \
    --argjson latitude "$latitude" \
    --argjson longitude "$longitude" \
    --argjson speed "$speed" \
    --argjson ignition "$ignition" \
    '{
      eventId:$event_id,
      schemaVersion:1,
      vehicleId:$vehicle_id,
      driverId:"driver-realtime",
      occurredAt:$timestamp,
      latitude:$latitude,
      longitude:$longitude,
      speedKph:$speed,
      headingDegrees:45,
      ignitionOn:$ignition,
      source:"driver-mobile-realtime",
      metadata:{
        deviceId:$device_id,
        simulationPhase:$phase
      }
    }'
}

# Fase offline: la app genera y conserva tres puntos sin tocar el backend.
jq -n \
  --argjson first "$(point 1 4.6200 -74.1000 12 true offline)" \
  --argjson second "$(point 2 4.6210 -74.0990 18 true offline)" \
  --argjson third "$(point 3 4.6220 -74.0980 24 true offline)" \
  '{telemetry:[$first,$second,$third]}' >"$mobile_queue"

offline_rows="$(
  docker compose exec -T timescaledb psql -U fleet -d fleet_monitoring -Atc \
    "SELECT count(*) FROM vehicle_telemetry WHERE vehicle_id = '${vehicle_id}';"
)"
[[ "$offline_rows" == "0" ]]
echo "phase 1/4: mobile offline queue contains 3 durable points; backend rows=0"

# Reconexión: el worker móvil vacía el lote y el tablero recibe los tres puntos.
reconnect_response="$(post_bulk "$(cat "$mobile_queue")")"
jq -e '.results | length == 3 and all(.status == "accepted")' \
  <<<"$reconnect_response" >/dev/null
for sequence in 1 2 3; do
  wait_for_sse_id "telemetry:${vehicle_id}-evt-${sequence}"
done
echo "phase 2/4: connectivity restored; 3 queued points synchronized through Kafka"

# Flujo en vivo: movimiento normal, exceso de velocidad, recuperación y apagado.
for sequence in 4 5 6 7; do
  case "$sequence" in
    4) telemetry="$(point 4 4.6230 -74.0970 38 true live)" ;;
    5) telemetry="$(point 5 4.6240 -74.0960 102 true speeding)" ;;
    6) telemetry="$(point 6 4.6250 -74.0950 42 true recovered)" ;;
    7) telemetry="$(point 7 4.6260 -74.0940 0 false ignition_off)" ;;
  esac
  response="$(post_bulk "$(jq -n --argjson telemetry "$telemetry" '{telemetry:[$telemetry]}')")"
  jq -e '.results | length == 1 and .[0].status == "accepted"' \
    <<<"$response" >/dev/null
  wait_for_sse_id "telemetry:${vehicle_id}-evt-${sequence}"
  sleep 1
done
wait_for_sse_id "alert:${vehicle_id}-evt-5:speeding"
wait_for_sse_id "alert:${vehicle_id}-evt-7:ignition_off"
echo "phase 3/4: dashboard received live movement plus speeding and ignition alerts"

# Reintento móvil del mismo evento: se acepta en Kafka, pero no duplica BD/SSE.
duplicate_payload="$(
  jq -n --argjson telemetry "$(point 5 4.6240 -74.0960 102 true speeding)" \
    '{telemetry:[$telemetry]}'
)"
post_bulk "$duplicate_payload" >/dev/null
sleep 1

telemetry_events="$(grep -c "id: telemetry:${vehicle_id}-evt-" "$stream_output" || true)"
speeding_alerts="$(grep -c "id: alert:${vehicle_id}-evt-5:speeding" "$stream_output" || true)"
ignition_alerts="$(grep -c "id: alert:${vehicle_id}-evt-7:ignition_off" "$stream_output" || true)"
[[ "$telemetry_events" == "7" ]]
[[ "$speeding_alerts" == "1" ]]
[[ "$ignition_alerts" == "1" ]]

database_result="$(
  docker compose exec -T timescaledb psql -U fleet -d fleet_monitoring -Atc \
    "SELECT count(*), count(DISTINCT event_id) FROM vehicle_telemetry WHERE vehicle_id = '${vehicle_id}';"
)"
[[ "$database_result" == "7|7" ]]

snapshot="$(curl -fsS "http://localhost:8080/api/v1/vehicles/latest?limit=1000")"
jq -e \
  --arg vehicle_id "$vehicle_id" \
  --arg event_id "${vehicle_id}-evt-7" \
  '.vehicles[] |
    select(
      .vehicleId == $vehicle_id and
      .eventId == $event_id and
      .speedKph == 0 and
      .ignitionOn == false and
      .metadata.simulationPhase == "ignition_off"
    )' <<<"$snapshot" >/dev/null

assistant="$(
  curl -fsS -X POST http://localhost:8080/api/v1/assistant/query \
    -H "content-type: application/json" \
    -d '{"question":"¿Qué vehículos llevan detenidos más de 20 minutos en zonas críticas?"}'
)"
jq -e '.intent == "stopped_vehicles" and (.vehicles | type == "array")' \
  <<<"$assistant" >/dev/null

curl -fsS http://localhost:3000 | grep -q "Monitoreo corporativo"
echo "phase 4/4: final dashboard state, idempotency and operational agent validated"
echo "realtime simulation passed: 7 positions, 2 alerts, 0 duplicates, final vehicle stopped"
