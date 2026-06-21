#!/usr/bin/env bash

set -euo pipefail

router_url="${DRUID_ROUTER_URL:-http://localhost:8888}"

curl -fsS -X POST \
  "${router_url}/druid/v2/sql" \
  -H "content-type: application/json" \
  -d '{
    "query": "SELECT \"vehicleId\", SUM(\"events\") AS events, SUM(\"distanceMeters\") AS distanceMeters, SUM(\"stoppedSeconds\") AS stoppedSeconds, MAX(\"maxSpeedKph\") AS maxSpeedKph FROM \"vehicle_telemetry_analytics\" GROUP BY 1 ORDER BY events DESC LIMIT 20",
    "resultFormat": "object"
  }'
echo
