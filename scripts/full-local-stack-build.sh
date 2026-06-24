#!/usr/bin/env bash
set -Eeuo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
RUN_DIR="${ROOT_DIR}/.local-run"
LOG_DIR="${RUN_DIR}/logs"
ARTIFACT_DIR="${ROOT_DIR}/mobile/build/artifacts"

API_HOST="${API_HOST:-0.0.0.0}"
API_PORT="${API_PORT:-8080}"
WEB_HOST="${WEB_HOST:-0.0.0.0}"
WEB_PORT="${WEB_PORT:-3000}"
PUBLIC_API_URL="${PUBLIC_API_URL:-http://localhost:${API_PORT}}"

POSTGRES_HOST="${POSTGRES_HOST:-localhost}"
POSTGRES_PORT="${POSTGRES_PORT:-5432}"
POSTGRES_DB="${POSTGRES_DB:-fleet_monitoring}"
POSTGRES_USER="${POSTGRES_USER:-fleet}"
POSTGRES_PASSWORD="${POSTGRES_PASSWORD:-fleet}"
POSTGRES_SSLMODE="${POSTGRES_SSLMODE:-disable}"
KAFKA_BROKERS="${KAFKA_BROKERS:-localhost:9092}"

INCLUDE_ANALYTICS="${INCLUDE_ANALYTICS:-true}"
RUN_TESTS="${RUN_TESTS:-false}"
BUILD_ANDROID="${BUILD_ANDROID:-true}"
BUILD_IOS="${BUILD_IOS:-auto}"
IOS_STRICT="${IOS_STRICT:-false}"
EAS_PROFILE="${EAS_PROFILE:-production}"
ANDROID_ARCHITECTURES="${ANDROID_ARCHITECTURES:-arm64-v8a}"
EXPO_PUBLIC_VEHICLE_ID="${EXPO_PUBLIC_VEHICLE_ID:-mi-a2-lite-physical}"
EXPO_PUBLIC_TELEMETRY_API_URLS="${EXPO_PUBLIC_TELEMETRY_API_URLS:-${PUBLIC_API_URL},http://localhost:${API_PORT}}"

BACKEND_PID_FILE="${RUN_DIR}/backend.pid"
FRONTEND_PID_FILE="${RUN_DIR}/frontend.pid"

log() {
  printf '[full-stack] %s\n' "$*"
}

fail() {
  printf '[full-stack] ERROR: %s\n' "$*" >&2
  exit 1
}

require_command() {
  command -v "$1" >/dev/null 2>&1 || fail "comando requerido no encontrado: $1"
}

port_is_open() {
  local port="$1"
  if command -v ss >/dev/null 2>&1; then
    ss -ltn "sport = :${port}" | grep -q ":${port}"
    return
  fi
  if command -v lsof >/dev/null 2>&1; then
    lsof -iTCP:"${port}" -sTCP:LISTEN >/dev/null 2>&1
    return
  fi
  return 1
}

wait_for_url() {
  local url="$1"
  local label="$2"
  local attempts="${3:-60}"
  local delay="${4:-1}"

  for _ in $(seq 1 "${attempts}"); do
    if curl -fsS "${url}" >/dev/null 2>&1; then
      log "${label} listo: ${url}"
      return 0
    fi
    sleep "${delay}"
  done
  fail "${label} no respondió a tiempo: ${url}"
}

wait_for_druid_router() {
  for _ in $(seq 1 90); do
    if curl -fsS "http://localhost:8888/status/health" >/dev/null 2>&1; then
      log "Druid router listo"
      return 0
    fi
    sleep 2
  done
  log "Druid router no respondió; continúo sin registrar supervisor automáticamente"
}

start_docker_stack() {
  log "levantando contenedores Docker"
  if [[ "${INCLUDE_ANALYTICS}" == "true" ]]; then
    docker compose --profile analytics up -d
  else
    docker compose up -d
  fi

  log "aplicando migraciones TimescaleDB"
  docker compose --profile tools run --rm migrate

  if [[ "${INCLUDE_ANALYTICS}" == "true" ]]; then
    wait_for_druid_router
    if [[ -x "${ROOT_DIR}/infra/druid/register-supervisor.sh" ]]; then
      log "registrando supervisor Druid"
      bash "${ROOT_DIR}/infra/druid/register-supervisor.sh" || log "registro Druid falló; revisar logs de Druid"
    fi
  fi
}

start_backend() {
  if port_is_open "${API_PORT}"; then
    log "backend ya tiene un proceso escuchando en puerto ${API_PORT}; no inicio otro"
    return 0
  fi

  log "levantando backend en :${API_PORT}"
  (
    cd "${ROOT_DIR}/backend"
    HTTP_ADDR="${API_HOST}:${API_PORT}" \
      POSTGRES_HOST="${POSTGRES_HOST}" \
      POSTGRES_PORT="${POSTGRES_PORT}" \
      POSTGRES_DB="${POSTGRES_DB}" \
      POSTGRES_USER="${POSTGRES_USER}" \
      POSTGRES_PASSWORD="${POSTGRES_PASSWORD}" \
      POSTGRES_SSLMODE="${POSTGRES_SSLMODE}" \
      KAFKA_BROKERS="${KAFKA_BROKERS}" \
      AGENT_LLM_API_KEY="${AGENT_LLM_API_KEY:-}" \
      AGENT_LLM_MODEL="${AGENT_LLM_MODEL:-}" \
      AGENT_LLM_BASE_URL="${AGENT_LLM_BASE_URL:-}" \
      go run ./cmd/telemetry-api
  ) >"${LOG_DIR}/backend.log" 2>&1 &
  printf '%s\n' "$!" >"${BACKEND_PID_FILE}"

  wait_for_url "http://localhost:${API_PORT}/health/ready" "backend"
}

start_frontend() {
  if port_is_open "${WEB_PORT}"; then
    log "frontend ya tiene un proceso escuchando en puerto ${WEB_PORT}; no inicio otro"
    return 0
  fi

  log "compilando frontend Next.js"
  (
    cd "${ROOT_DIR}/frontend"
    NEXT_PUBLIC_TELEMETRY_API_URL="${PUBLIC_API_URL}" npm run build
  )

  log "levantando frontend en :${WEB_PORT}"
  (
    cd "${ROOT_DIR}/frontend"
    NEXT_PUBLIC_TELEMETRY_API_URL="${PUBLIC_API_URL}" \
      npm run start -- --hostname "${WEB_HOST}" --port "${WEB_PORT}"
  ) >"${LOG_DIR}/frontend.log" 2>&1 &
  printf '%s\n' "$!" >"${FRONTEND_PID_FILE}"

  wait_for_url "http://localhost:${WEB_PORT}" "frontend"
}

run_quality_gate() {
  if [[ "${RUN_TESTS}" != "true" ]]; then
    return 0
  fi

  log "ejecutando pruebas backend"
  (cd "${ROOT_DIR}/backend" && go test ./...)

  log "ejecutando pruebas frontend"
  (cd "${ROOT_DIR}/frontend" && npm test)

  log "ejecutando pruebas mobile"
  (cd "${ROOT_DIR}/mobile" && npm test)
}

build_android_apk() {
  if [[ "${BUILD_ANDROID}" != "true" ]]; then
    log "build Android omitido por BUILD_ANDROID=${BUILD_ANDROID}"
    return 0
  fi

  log "generando APK Android release"
  mkdir -p "${ARTIFACT_DIR}"
  (
    cd "${ROOT_DIR}"
    EXPO_PUBLIC_TELEMETRY_API_URL="${PUBLIC_API_URL}" \
      EXPO_PUBLIC_TELEMETRY_API_URLS="${EXPO_PUBLIC_TELEMETRY_API_URLS}" \
      EXPO_PUBLIC_VEHICLE_ID="${EXPO_PUBLIC_VEHICLE_ID}" \
      ./mobile/android/gradlew -p mobile/android assembleRelease \
      -PreactNativeArchitectures="${ANDROID_ARCHITECTURES}"
  )

  local release_apk="${ROOT_DIR}/mobile/android/app/build/outputs/apk/release/app-release.apk"
  [[ -f "${release_apk}" ]] || fail "Gradle terminó sin generar APK: ${release_apk}"
  cp "${release_apk}" "${ARTIFACT_DIR}/fleet-driver-release.apk"
  log "APK generado: ${ARTIFACT_DIR}/fleet-driver-release.apk"
}

build_ios_ipa() {
  if [[ "${BUILD_IOS}" == "false" ]]; then
    log "build iOS omitido por BUILD_IOS=false"
    return 0
  fi

  if [[ "$(uname -s)" == "Darwin" && -d "${ROOT_DIR}/mobile/ios" && -x "$(command -v xcodebuild || true)" ]]; then
    log "generando IPA iOS local con Xcode"
    fail "build iOS local requiere configuración de firma/exportOptions.plist; configura mobile/ios y rerun con tu perfil de firma"
  fi

  if [[ -f "${ROOT_DIR}/mobile/eas.json" ]] && [[ -n "${EAS_TOKEN:-}" ]]; then
    log "generando IPA iOS con EAS remoto usando perfil ${EAS_PROFILE}"
    (
      cd "${ROOT_DIR}/mobile"
      npx eas-cli build --platform ios --profile "${EAS_PROFILE}" --non-interactive --wait
    )
    log "EAS completó el build iOS; descarga el .ipa desde el enlace emitido por EAS"
    return 0
  fi

  local message="IPA no generado: este entorno no tiene macOS/Xcode ni carpeta mobile/ios, y tampoco hay mobile/eas.json con EAS_TOKEN para build remoto"
  if [[ "${IOS_STRICT}" == "true" || "${BUILD_IOS}" == "true" ]]; then
    fail "${message}"
  fi
  log "${message}"
}

print_summary() {
  log "stack local listo"
  log "backend:  http://localhost:${API_PORT}"
  log "frontend: http://localhost:${WEB_PORT}"
  log "logs:     ${LOG_DIR}"
  log "pids:     ${RUN_DIR}"
  log "artefactos móviles: ${ARTIFACT_DIR}"
}

main() {
  require_command docker
  require_command curl
  require_command go
  require_command npm
  require_command node

  mkdir -p "${LOG_DIR}" "${ARTIFACT_DIR}"

  start_docker_stack
  start_backend
  start_frontend
  run_quality_gate
  build_android_apk
  build_ios_ipa
  print_summary
}

main "$@"
