# Fleet Monitoring Platform

Monorepo de una plataforma de monitoreo de flotas con ingesta asíncrona,
telemetría en tiempo real, analítica, agente operativo seguro y aplicación móvil
offline-first.

## Estado

El proyecto es un MVP técnico reproducible. El flujo crítico, la carga, la
analítica, el portal y el ciclo móvil offline fueron verificados. No incluye
autenticación, aislamiento multi-tenant ni un despliegue AWS aplicado.

La trazabilidad detallada está en [STATUS.md](STATUS.md) y
[CHANGELOG.md](CHANGELOG.md).

## Arquitectura

```text
Mobile / clientes
       |
       v
Go HTTP API --202--> Kafka vehicle.telemetry.v1
                         |
                         v
                  Consumidor idempotente
                    |             |
                    v             v
              TimescaleDB       SSE/alertas --> Portal Next.js
                    |
                    v
             Outbox transaccional
                    |
                    v
        Kafka vehicle.telemetry.analytics.v1 --> Druid
```

Principios principales:

- El borde HTTP publica en Kafka; no escribe directamente en TimescaleDB.
- El consumidor confirma persistencia antes de emitir SSE.
- `eventId` proporciona idempotencia; mensajes no procesables llegan a DLQ.
- El outbox conserva eventos analíticos durante fallos de Kafka.
- Mobile persiste antes de red y sincroniza por lotes.
- El agente IA produce planes tipados; nunca SQL libre.

## Componentes

| Componente | Tecnología | Responsabilidad |
| --- | --- | --- |
| `backend` | Go | Ingesta, consumidor Kafka, persistencia, SSE, alertas y agente. |
| `frontend` | Next.js, React, MapLibre | Dashboard, mapa, estado SSE y chat. |
| `mobile` | Expo, React Native, WatermelonDB | Captura GPS offline y sincronización. |
| `infra/timescaledb` | SQL | Hypertable, compresión, deduplicación, geocercas y outbox. |
| `infra/druid` | Druid | Ingesta Kafka y consultas analíticas. |
| `infra/aws` | Terraform | VPC, ALB HTTPS, ECS, MSK, secretos, logs y autoscaling. |

## Demo en un comando

Requisitos: Go 1.24.4, Node.js 20+, npm y Docker Compose.

```sh
npm ci --prefix frontend
make demo
```

`make demo` levanta TimescaleDB/Kafka, aplica migraciones, inicia API y portal,
ejecuta el smoke end-to-end y mantiene:

- Portal: `http://localhost:3000`
- API: `http://localhost:8080`
- Readiness: `http://localhost:8080/health/ready`

Presiona `Ctrl-C` para detener procesos y contenedores. Para validación no
interactiva:

```sh
DEMO_HOLD=0 make demo
```

## Stack local completo y artefactos móviles

Para levantar contenedores, aplicar migraciones, iniciar backend/frontend y
generar la APK Android release en un solo flujo:

```sh
./scripts/full-local-stack-build.sh
```

La guía completa de uso, variables, logs, APK e IPA está en
[docs/run-local-stack.md](docs/run-local-stack.md).

## Arranque manual

```sh
cp .env.example .env
docker compose up -d --wait timescaledb kafka
docker compose --profile tools run --rm migrate
```

En terminales separadas:

```sh
cd backend && go run ./cmd/telemetry-api
cd frontend && npm ci && npm run dev
cd mobile && npm ci && npm run start
```

Para la captura background móvil se requiere una development/release build;
Expo Go no ejecuta el servicio Android necesario.

## Contrato de telemetría

Campos principales:

| Campo | Regla |
| --- | --- |
| `eventId` | Identidad idempotente estable entre reintentos. |
| `schemaVersion` | Actualmente `1`. |
| `vehicleId` | Vehículo emisor. |
| `occurredAt` | Timestamp UTC del dispositivo. |
| `latitude`, `longitude` | Coordenadas válidas. |
| `speedKph`, `headingDegrees` | Métricas no negativas y rumbo válido. |
| `ignitionOn`, `source`, `metadata` | Estado y contexto del evento. |

Tópicos:

- `vehicle.telemetry.v1`: comandos de telemetría.
- `vehicle.telemetry.dlq.v1`: mensajes permanentes o agotados.
- `vehicle.telemetry.analytics.v1`: eventos enriquecidos para Druid.

## API

El contrato Swagger/OpenAPI está documentado en
[docs/openapi.yaml](docs/openapi.yaml).

- `POST /api/v1/telemetry`: publica un evento y responde `202` tras confirmación
  de Kafka.
- `POST /api/v1/telemetry/bulk`: hasta 1000 eventos, resultado por `eventId`.
- `GET /api/v1/vehicles/latest?limit=500`: snapshot inicial del portal.
- `GET /api/v1/vehicles/{vehicleId}/telemetry/latest`: último punto.
- `GET /api/v1/telemetry/stream`: SSE tipado `telemetry` y `alert`.
- `POST /api/v1/assistant/query`: consulta operacional.
- `GET /api/v1/settings/alert-policy`: consulta política de alertas.
- `PUT /api/v1/settings/alert-policy`: actualiza límite de velocidad.
- `GET /health/live`: salud del proceso.
- `GET /health/ready`: TimescaleDB, Kafka y consumidor.
- `GET /healthz`: alias de liveness.

## Configuración

El backend usa variables de entorno:

- `HTTP_ADDR`
- `POSTGRES_HOST`, `POSTGRES_PORT`, `POSTGRES_DB`, `POSTGRES_USER`,
  `POSTGRES_PASSWORD`, `POSTGRES_SSLMODE`
- `KAFKA_BROKERS`, `KAFKA_TELEMETRY_TOPIC`,
  `KAFKA_TELEMETRY_DLQ_TOPIC`, `KAFKA_TELEMETRY_ANALYTICS_TOPIC`,
  `KAFKA_CONSUMER_GROUP`
- `AGENT_LLM_API_KEY`, `AGENT_LLM_MODEL`, `AGENT_LLM_BASE_URL` opcionales.

Frontend y mobile usan respectivamente `NEXT_PUBLIC_TELEMETRY_API_URL` y
`EXPO_PUBLIC_TELEMETRY_API_URL`. La app móvil también acepta
`EXPO_PUBLIC_TELEMETRY_API_URLS` como lista separada por comas; el transporte
intenta todos los endpoints, recuerda el último exitoso y al recuperar red
drena la cola local por lotes hasta quedar en cero.

Para una APK conectada por USB al backend local:

```sh
adb reverse tcp:8080 tcp:8080
```

Para una APK en el mismo Wi-Fi del servidor, compilar con la IP LAN actual del
PC como fallback:

```sh
EXPO_PUBLIC_TELEMETRY_API_URLS=http://192.168.1.50:8080,http://localhost:8080 \
EXPO_PUBLIC_VEHICLE_ID=mi-a2-lite-physical \
./gradlew -p mobile/android assembleRelease
```

Si cambia la red del PC y cambia su IP, recompila o usa un hostname/DNS estable
que resuelva al backend. El plugin
`mobile/plugins/withLocalApiNetworkSecurity.js` permite HTTP para validación
local por USB/LAN; en producción se debe publicar el backend por HTTPS y usar
una política de red estricta.

No se deben versionar credenciales. AWS usa Secrets Manager; el frontend debe
construirse con la URL pública porque Next.js incorpora variables `NEXT_PUBLIC`
durante build.

## Agente operativo

`AgentPlanner` convierte lenguaje natural en un plan dentro de intents
allow-listed. `FleetTool` ejecuta consultas parametrizadas con límites. Sin
credenciales se usa el planner determinista; con proveedor OpenAI-compatible se
activa JSON mode y fallback automático.

La evidencia de seguridad está en [docs/ai-audit.md](docs/ai-audit.md).

## Auditoría del desarrollo agéntico

El PDF evalúa el criterio para corregir propuestas deficientes de la IA. Casos
documentados y verificados:

1. Se rechazó generar SQL libre desde lenguaje natural. El diseño final usa
   `AgentPlanner` y `FleetTool`: intents allow-listed, filtros validados y
   consultas parametrizadas.
2. Se rechazó escribir telemetría directamente desde HTTP a TimescaleDB. El
   flujo final usa Kafka como frontera asíncrona, consumidor idempotente, DLQ y
   outbox.
3. Se rechazó eliminar lotes móviles completos ante una respuesta bulk. La cola
   aplica acknowledgements por `eventId` y conserva rechazados.
4. Se rechazó acoplar la tarea GPS background al ciclo React. TaskManager se
   define globalmente y restaura el servicio Android de forma idempotente.

El contexto agéntico se controla mediante `AGENTS.md`, `STACK.md`, `STATUS.md`,
skills locales y validaciones ejecutables antes de cerrar cada pendiente. El
detalle está en [docs/ai-audit.md](docs/ai-audit.md).

## Pruebas

Los tests unitarios propios viven en carpetas dedicadas para no confundirse con
código de dominio o producción:

- Backend dominio: `backend/tests/unit/domain`.
- Frontend: `frontend/tests/unit`.
- Mobile: `mobile/tests/unit`.

En Go algunos tests de adaptadores permanecen junto al paquete cuando validan
detalles no exportados; moverlos obligaría a exponer internals y degradaría la
arquitectura.

```sh
cd backend && go test -race ./...
cd frontend && npm test && npm run build
cd mobile && npm run typecheck && npm test
make integration
make smoke
make functional
make realtime-simulation
make load VEHICLES=200 DURATION=2m
make analytics-smoke
```

`make functional` compila el portal en modo producción y valida el contrato
real de la aplicación móvil: publicación bulk, Kafka, persistencia,
actualización SSE de telemetría/alertas y disponibilidad del portal.

`make realtime-simulation` reproduce una jornada operativa completa: cola móvil
offline, reconexión y sincronización en lote, recorrido GPS en vivo, exceso de
velocidad, apagado de ignición, reintento duplicado, actualización del tablero
por SSE, snapshot final y consulta al agente.

Resultados de carga: [docs/load-test-results.md](docs/load-test-results.md).

## Analítica Druid

```sh
make analytics-up
make analytics-register
make analytics-smoke
make analytics-down
```

El datasource `vehicle_telemetry_analytics` agrega eventos enriquecidos con
distancia Haversine y tiempo detenido.

## Infraestructura y CI/CD

- Compose local: [docker-compose.yml](docker-compose.yml).
- Terraform: [infra/aws/README.md](infra/aws/README.md).
- CI global: `.github/workflows/ci.yml`.
- Validación Terraform: `.github/workflows/terraform.yml`.
- APK Android: `.github/workflows/mobile.yml` y `mobile/fastlane/Fastfile`.

Terraform se valida con `fmt`, `validate` y TFLint AWS, pero no se ejecuta
`terraform apply`.

## Limitaciones

- Sin autenticación, autorización ni separación multi-tenant.
- Kafka en AWS permanece plaintext dentro de red privada hasta implementar
  TLS/IAM en el adaptador.
- TimescaleDB se modela como backing service administrado externo porque RDS
  PostgreSQL estándar no reemplaza hypertables y políticas de compresión.
- Falta una tarea AWS one-off para migraciones.
- El outbox entrega al menos una vez; Druid debe reconciliar por `eventId`.
- iOS puede espaciar o suspender ubicación background.
- No se han definido SLO, alta disponibilidad completa ni costos de producción.

## Documentación

- [PDF fuente](<Prueba Técnica Senior Fullstack - Nivel Ejecutivo.pdf>)
- [Auditoría IA](docs/ai-audit.md)
- [Auditoría 12 factores](docs/12-factor-audit.md)
- [Resultados de carga](docs/load-test-results.md)
- [Matriz de requisitos](docs/requirements-matrix.md)
- [Guion de sustentación](docs/presentation-script.md)
