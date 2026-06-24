#!/usr/bin/env bash

set -euo pipefail

api_url="${API_URL:-http://localhost:8080}"
druid_url="${DRUID_ROUTER_URL:-http://localhost:8888}"
suffix="$(date +%s%N)"
vehicle_id="veh-analytics-smoke-${suffix}"
now_epoch="$(date +%s)"
first_at="$(date -u -d "@$((now_epoch - 90))" +%Y-%m-%dT%H:%M:%SZ)"
second_at="$(date -u -d "@$((now_epoch - 60))" +%Y-%m-%dT%H:%M:%SZ)"

post_point() {
  local event_id="$1"
  local occurred_at="$2"
  local latitude="$3"
  local longitude="$4"

  curl -fsS -X POST "${api_url}/api/v1/telemetry" \
    -H "content-type: application/json" \
    -d "{
      \"eventId\":\"${event_id}\",
      \"schemaVersion\":1,
      \"vehicleId\":\"${vehicle_id}\",
      \"occurredAt\":\"${occurred_at}\",
      \"latitude\":${latitude},
      \"longitude\":${longitude},
      \"speedKph\":0,
      \"headingDegrees\":0,
      \"ignitionOn\":true,
      \"source\":\"analytics-smoke\",
      \"metadata\":{}
    }" >/dev/null
}

post_point "evt-${suffix}-1" "$first_at" 4.6200 -74.0800
post_point "evt-${suffix}-2" "$second_at" 4.6201 -74.0801

query="$(
  printf 'SELECT SUM("events") AS "events", SUM("distanceMeters") AS "distanceMeters", SUM("stoppedSeconds") AS "stoppedSeconds" FROM "vehicle_telemetry_analytics" WHERE "vehicleId" = %s' \
    "'${vehicle_id}'"
)"

result="[]"
for _ in $(seq 1 60); do
  if candidate="$(
    jq -n --arg query "$query" '{query:$query,resultFormat:"object"}' |
      curl -fsS -X POST "${druid_url}/druid/v2/sql" \
        -H "content-type: application/json" \
        --data-binary @- 2>/dev/null
  )"; then
    result="$candidate"
    if events="$(jq -er '.[0].events // 0' <<<"$result" 2>/dev/null)" &&
      [[ "$events" == "2" ]]; then
      break
    fi
  fi
  sleep 2
done

events="$(jq -r '.[0].events // 0' <<<"$result")"
distance="$(jq -r '.[0].distanceMeters // 0' <<<"$result")"
stopped="$(jq -r '.[0].stoppedSeconds // 0' <<<"$result")"

if [[ "$events" != "2" ]]; then
  echo "expected 2 events, got: $result" >&2
  exit 1
fi
if ! awk "BEGIN { exit !(${distance} > 0) }"; then
  echo "expected positive distance, got: $distance" >&2
  exit 1
fi
if ! awk "BEGIN { exit !(${stopped} >= 29.9 && ${stopped} <= 30.1) }"; then
  echo "expected approximately 30 stopped seconds, got: $stopped" >&2
  exit 1
fi

echo "analytics smoke passed: events=${events} distanceMeters=${distance} stoppedSeconds=${stopped}"
