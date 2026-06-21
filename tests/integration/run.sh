#!/usr/bin/env bash

set -euo pipefail

project="monitoring-integration"
compose=(docker compose -p "$project" -f docker-compose.test.yml)

cleanup() {
  "${compose[@]}" down -v --remove-orphans >/dev/null 2>&1 || true
}
trap cleanup EXIT

"${compose[@]}" up -d --wait timescaledb-test kafka-test
"${compose[@]}" run --rm migrate-test

(
  cd backend
  INTEGRATION_POSTGRES_PORT=55432 \
  INTEGRATION_KAFKA_BROKER=localhost:19092 \
    go test -tags=integration -count=1 ./internal/adapters/timescaledb ./internal/adapters/kafka
)
