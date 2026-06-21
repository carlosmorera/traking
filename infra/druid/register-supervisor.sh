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

curl -fsS -X POST \
  "${router_url}/druid/indexer/v1/supervisor" \
  -H "content-type: application/json" \
  --data-binary "@${supervisor_file}"

echo
echo "Druid supervisor registered"
