#!/usr/bin/env bash

set -euo pipefail

backend_log="$(mktemp)"
frontend_log="$(mktemp)"
backend_pid=""
frontend_pid=""
hold="${DEMO_HOLD:-1}"

cleanup() {
  if [[ -n "$frontend_pid" ]]; then
    kill "$frontend_pid" 2>/dev/null || true
    wait "$frontend_pid" 2>/dev/null || true
  fi
  if [[ -n "$backend_pid" ]]; then
    kill "$backend_pid" 2>/dev/null || true
    wait "$backend_pid" 2>/dev/null || true
  fi
  docker compose down --remove-orphans >/dev/null 2>&1 || true
  rm -f "$backend_log" "$frontend_log"
}
trap cleanup EXIT INT TERM

docker compose up -d --wait timescaledb kafka
docker compose --profile tools run --rm migrate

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
    npm run dev -- --hostname 0.0.0.0
) >"$frontend_log" 2>&1 &
frontend_pid=$!

wait_for_url() {
  local name="$1"
  local url="$2"
  local pid="$3"
  local log_file="$4"

  for _ in $(seq 1 90); do
    if curl -fsS "$url" >/dev/null 2>&1; then
      return 0
    fi
    if ! kill -0 "$pid" 2>/dev/null; then
      break
    fi
    sleep 1
  done

  cat "$log_file" >&2
  echo "$name did not become ready at $url" >&2
  return 1
}

wait_for_url "backend" "http://localhost:8080/health/ready" "$backend_pid" "$backend_log"
wait_for_url "frontend" "http://localhost:3000" "$frontend_pid" "$frontend_log"

bash tests/smoke/ingestion.sh

echo
echo "Fleet Monitoring demo is ready"
echo "Portal:  http://localhost:3000"
echo "API:     http://localhost:8080"
echo "Health:  http://localhost:8080/health/ready"
echo

if [[ "$hold" == "0" ]]; then
  exit 0
fi

echo "Press Ctrl-C to stop the demo and remove local containers."
while true; do
  if ! kill -0 "$backend_pid" 2>/dev/null; then
    cat "$backend_log" >&2
    exit 1
  fi
  if ! kill -0 "$frontend_pid" 2>/dev/null; then
    cat "$frontend_log" >&2
    exit 1
  fi
  sleep 2
done
