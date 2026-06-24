#!/usr/bin/env bash

set -euo pipefail

router_url="${DRUID_ROUTER_URL:-http://localhost:8888}"
supervisor_file="${DRUID_SUPERVISOR_FILE:-infra/druid/vehicle-telemetry-supervisor.json}"
topic="${KAFKA_TELEMETRY_ANALYTICS_TOPIC:-vehicle.telemetry.analytics.v1}"

docker compose exec -T kafka /opt/kafka/bin/kafka-topics.sh \
  --bootstrap-server localhost:9092 \
  --create \
  --if-not-exists \
  --topic "$topic" \
  --partitions 1 \
  --replication-factor 1 >/dev/null

for _ in $(seq 1 120); do
  if curl -fsS "${router_url}/status/health" >/dev/null 2>&1; then
    break
  fi
  sleep 2
done

if ! curl -fsS "${router_url}/status/health" >/dev/null; then
  echo "Druid router did not become healthy" >&2
  exit 1
fi

curl -sS -o /dev/null -X POST \
  "${router_url}/druid/indexer/v1/supervisor/vehicle_telemetry/terminate" || true

response_file="$(mktemp)"
trap 'rm -f "$response_file"' EXIT
registered=false

for _ in $(seq 1 60); do
  status="$(
    curl -sS -o "$response_file" -w "%{http_code}" -X POST \
      "${router_url}/druid/indexer/v1/supervisor" \
      -H "content-type: application/json" \
      --data-binary "@${supervisor_file}" || true
  )"
  if [[ "$status" =~ ^2[0-9][0-9]$ ]]; then
    registered=true
    cat "$response_file"
    break
  fi
  sleep 2
done

if [[ "$registered" != "true" ]]; then
  echo "Druid supervisor registration failed after waiting for the Overlord" >&2
  cat "$response_file" >&2
  exit 1
fi

echo
echo "Druid supervisor registered"
