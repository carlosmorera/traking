#!/usr/bin/env bash

set -euo pipefail

backend_log="$(mktemp)"
backend_pid=""

cleanup() {
  if [[ -n "$backend_pid" ]]; then
    kill "$backend_pid" 2>/dev/null || true
    wait "$backend_pid" 2>/dev/null || true
  fi
  docker compose down -v --remove-orphans >/dev/null 2>&1 || true
  rm -f "$backend_log"
}
trap cleanup EXIT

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

ready="false"
for _ in $(seq 1 90); do
  if curl -fsS http://localhost:8080/health/ready >/dev/null 2>&1; then
    ready="true"
    break
  fi
  if ! kill -0 "$backend_pid" 2>/dev/null; then
    break
  fi
  sleep 1
done

if [[ "$ready" != "true" ]]; then
  cat "$backend_log" >&2
  echo "backend did not become ready" >&2
  exit 1
fi

bash tests/smoke/ingestion.sh
