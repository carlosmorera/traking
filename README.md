# Fleet Monitoring Platform

Monorepo base para un portal corporativo de monitoreo de flotas con ingesta de telemetria en tiempo real, almacenamiento de series de tiempo, dashboards analiticos y una app offline-first para conductores.

## Stack implementado

- Backend Go con arquitectura hexagonal (`domain`, `ports`, `application`, `adapters`).
- Kafka en modo KRaft para eventos de telemetria.
- TimescaleDB para coordenadas y eventos de alta frecuencia.
- Apache Druid con especificacion de ingestion desde Kafka.
- Portal Next.js consumiendo telemetria en vivo por SSE.
- App React Native/Expo con WatermelonDB y sincronizacion por lotes.

## Arranque local

1. Copia variables:

```sh
cp .env.example .env
```

2. Levanta infraestructura:

```sh
docker compose up -d timescaledb kafka
```

Para un arranque por etapas, levanta primero `timescaledb` y `kafka`. La
analitica se inicia despues mediante:

```sh
make analytics-up
make analytics-register
make analytics-smoke
```

3. Ejecuta migraciones:

```sh
docker compose --profile tools run --rm migrate
```

4. Levanta backend:

```sh
cd backend
go mod download
go run ./cmd/telemetry-api
```

5. Levanta portal:

```sh
cd frontend
npm install
npm run dev
```

6. Levanta mobile:

```sh
cd mobile
npm install
npm run start
```

## Endpoints principales

- `POST /api/v1/telemetry` valida y publica telemetria en Kafka.
- `POST /api/v1/telemetry/bulk` publica hasta 1000 eventos y devuelve resultado
  por elemento.
- `GET /api/v1/vehicles/{vehicleId}/telemetry/latest` consulta la ultima coordenada.
- `GET /api/v1/vehicles/latest?limit=500` devuelve el último punto por vehículo
  para hidratar el portal antes de recibir nuevos eventos.
- `GET /api/v1/telemetry/stream` emite eventos SSE en tiempo real.
- `POST /api/v1/assistant/query` consulta el agente operativo.
- `GET /healthz` alias compatible de liveness.
- `GET /health/live` confirma que el proceso HTTP esta activo.
- `GET /health/ready` comprueba Kafka y TimescaleDB y devuelve `503` si una
  dependencia no esta disponible.

La API HTTP no escribe directamente en TimescaleDB. El consumidor Kafka
persiste cada `eventId` de forma idempotente y emite SSE solo despues de
confirmar la transaccion. Los mensajes no procesables se publican en
`vehicle.telemetry.dlq.v1`.

Después de persistir, el procesador consulta el punto anterior, calcula
distancia Haversine y tiempo detenido, y publica el evento enriquecido en
`vehicle.telemetry.analytics.v1`. Druid consume este tópico en el datasource
`vehicle_telemetry_analytics`.

El portal abre SSE y solicita el snapshot inicial en paralelo. La mezcla compara
`occurredAt`, por lo que una respuesta REST tardía o telemetría fuera de orden
no reemplaza una posición más reciente.

El mapa operativo usa MapLibre GL JS con tiles de OpenStreetMap. Los puntos se
actualizan mediante una fuente GeoJSON sin reconstruir el mapa, distinguen
vehículos detenidos y en movimiento, permiten inspeccionar velocidad y pueden
reencuadrarse sobre toda la flota.

El stream emite eventos separados `telemetry` y `alert`. Actualmente se generan
alertas críticas por velocidad mayor a 90 km/h y advertencias por ignición
apagada. EventSource reconecta automáticamente; la UI muestra `reconnecting` y
conserva el snapshot y las alertas recibidas durante la interrupción.

## Agente operativo

El agente separa planificación y ejecución mediante `AgentPlanner` y
`FleetTool`. Los planes solo admiten intents tipados; el texto del usuario y la
salida del modelo nunca se convierten en SQL.

Sin configuración externa se usa el planner determinista. Para habilitar un
proveedor OpenAI-compatible:

```sh
export AGENT_LLM_API_KEY=...
export AGENT_LLM_MODEL=...
# Opcional para proveedores compatibles:
export AGENT_LLM_BASE_URL=https://provider.example/v1
```

Si el proveedor falla o devuelve una respuesta inválida, el agente usa el
planner determinista. La salida LLM se solicita en JSON mode, rechaza campos
desconocidos y valida intent, duración y filtros antes de ejecutar herramientas.

Las zonas operativas se almacenan en `geofences`. La migración 003 crea las
restricciones de coordenadas y carga de forma idempotente `Bogota Centro` y
`Corredor Calle 80`; el agente consulta únicamente zonas activas y puede limitar
la búsqueda a zonas críticas.


## Auditoria de IA

1. La primera propuesta natural para el agente operativo era traducir lenguaje natural a SQL libre. Se rechazo porque expone TimescaleDB a prompt injection y consultas costosas. La implementacion actual usa `tmc/langchaingo/prompts` para normalizar el plan conversacional, pero ejecuta solo intents allow-listed con consultas parametrizadas.

2. El primer enfoque de ingesta HTTP escribia directo a persistencia sin proteccion ante saturacion. Se agrego un wrapper de circuit breaker en el adaptador resiliente y reintentos acotados en la capa de aplicacion para evitar martillar TimescaleDB cuando esta degradado.

## Pruebas y caos

- Backend: `cd backend && go test ./...`
- Integracion aislada: `make integration`
- Web: `cd frontend && npm test && npm run build`
- Mobile: `cd mobile && npm run typecheck`
- Carga/caos: `make load VEHICLES=200 DURATION=2m`
- Smoke end-to-end: `make smoke`
- Analitica Druid: `make analytics-smoke`

El escenario k6 simula cientos de vehiculos, 10% de duplicados y 5% de eventos invalidos esperados.
Los resultados verificados estan en `docs/load-test-results.md`.

## IaC y CI/CD

- Docker Compose local en `docker-compose.yml`.
- Terraform AWS base en `infra/aws`.
- CI mobile en `.github/workflows/mobile.yml`.
- Fastlane mobile en `mobile/fastlane/Fastfile`.
