# Changelog

## [Unreleased]

### Added

- 2026-06-23: agregado contrato Swagger/OpenAPI en `docs/openapi.yaml` para los
  recursos backend: health checks, ingesta de telemetría individual y bulk,
  snapshot de vehículos, SSE de telemetría/alertas, agente operativo y política
  configurable de alertas. `README.md` referencia el contrato y lista los
  endpoints de configuración de alertas.
- 2026-06-23: agregado `@vitest/coverage-v8` en `frontend/package.json` y
  `frontend/package-lock.json` para habilitar medición real de cobertura del
  portal con `vitest run --coverage`.
- 2026-06-23: reorganizados tests unitarios en directorios explícitos
  `backend/tests/unit/domain`, `frontend/tests/unit` y `mobile/tests/unit`.
  Los tests de dominio Go ahora se ejecutan como paquete externo `domain_test`
  para no mezclarse con la implementación del dominio; frontend y mobile
  actualizan imports/scripts para resolver los casos desde carpetas dedicadas.
  `README.md` documenta la convención y la excepción técnica de tests de
  adaptadores Go que validan internals no exportados.
- 2026-06-23: agregada la guía `docs/run-local-stack.md` y enlace desde
  `README.md` para documentar cómo ejecutar `scripts/full-local-stack-build.sh`,
  qué servicios levanta, cómo generar APK, cómo configurar endpoints móviles y
  cuáles son las condiciones reales para producir un IPA.
- 2026-06-23: agregado `scripts/full-local-stack-build.sh` para levantar el
  stack local completo con Docker, migraciones, backend, frontend y generación
  de artefacto Android release. El script deja explícita la ruta válida para
  iOS: build local solo en macOS/Xcode con proyecto `mobile/ios`, o build remoto
  con EAS configurado mediante `mobile/eas.json` y `EAS_TOKEN`.

### Fixed

- 2026-06-23: corregido el preflight CORS del backend para permitir
  `PUT /api/v1/settings/alert-policy` desde el panel web. Se agregó cobertura en
  `backend/cmd/telemetry-api/main_test.go` para evitar que la aplicación del
  límite de velocidad vuelva a fallar en navegador aunque funcione por `curl`.

### Added

- 2026-06-23: se agregó configuración operativa de política de alertas con
  `GET/PUT /api/v1/settings/alert-policy` y un campo en el panel web de
  alertas para cambiar el límite de exceso de velocidad sin recompilar. El
  `TelemetryProcessor` usa la política vigente para nuevos eventos y la
  validación E2E confirmó que 40 km/h no alerta con límite 45, pero sí alerta
  con límite 30.
- 2026-06-23: el agente operativo backend agrega el intent
  `low_speed_vehicles` para responder consultas como “vehículos que transiten a
  menos de 10 km” con umbral extraído del lenguaje natural. La consulta usa el
  último estado real por vehículo en `vehicle_telemetry`, devuelve `lowSpeed`
  en `AgentAnswer` y el chat web renderiza vehículo, velocidad y hora del evento.
- 2026-06-23: el agente operativo backend agrega el intent
  `speeding_vehicles` para responder consultas como “vehículos con exceso de
  velocidad” usando datos reales de `vehicle_telemetry` con umbral `speed_kph >
  90`. Si no existen registros devuelve una respuesta vacía explícita en lugar
  de `unsupported agent intent`; el contrato `AgentAnswer` incluye `speeding` y
  el chat web renderiza vehículo, velocidad y hora del evento.
- 2026-06-23: el agente operativo backend agrega el intent
  `fleet_analytics_summary` para responder consultas de distancia recorrida,
  tiempo detenido y métricas agregadas por vehículo sin generar SQL libre. El
  contrato `AgentAnswer` ahora incluye `analytics`, el planner OpenAI-compatible
  permite el nuevo intent, TimescaleDB expone un resumen seguro desde el outbox
  analítico y el chat web renderiza las métricas por vehículo. El
  `FallbackPlanner` prioriza la clasificación determinística para consultas
  operativas soportadas antes de invocar el LLM local, evitando timeouts y
  reclasificaciones incorrectas como `stopped_vehicles`.
- 2026-06-23: se agregó `ai/ollama/Modelfile.fleet-ops` y
  `ai/ollama/README.md` para crear el agente local `fleet-ops-local` sobre
  `qwen2.5-coder:3b`, especializado en la arquitectura del proyecto FleetOps,
  telemetría offline-first, Go/TimescaleDB/Kafka/Druid, React y React Native.
  La configuración limita el contexto a 4096 tokens para ajustarse a la VRAM
  disponible de la NVIDIA GeForce MX330 y documenta alternativas de modelo
  según recursos locales.

### Changed

- 2026-06-23: el umbral operativo de exceso de velocidad baja de 90 km/h a
  30 km/h en `domain.BuildFleetAlerts`, el intent `speeding_vehicles` del
  agente y la consulta segura de TimescaleDB. Las respuestas de “vehículos con
  exceso de velocidad” ahora usan `speed_kph > 30`.
- 2026-06-23: `ai/ollama/Modelfile.fleet-ops` y `ai/ollama/README.md`
  reenfocan el modelo local `fleet-ops-local` como `FleetOps Analytics Agent`.
  El rol queda limitado a analítica operacional de flota: estado actual en
  TimescaleDB, métricas agregadas en Druid, flujo Kafka, vehículos detenidos,
  zonas críticas, calidad GPS y consistencia entre portal y pipeline analítico,
  evitando SQL destructivo o métricas inventadas.
- 2026-06-23: `mobile/src/adapters/telemetryTransport.ts` ahora soporta
  múltiples endpoints configurados por `EXPO_PUBLIC_TELEMETRY_API_URLS`,
  prioriza el último endpoint exitoso y prueba los demás al recuperar red.
  `mobile/src/domain/telemetryEndpoint.ts` centraliza normalización,
  deduplicación y fallback a `localhost`; la política Android de red local
  permite HTTP para validaciones físicas por USB/LAN y el README documenta la
  compilación con IP LAN del servidor.
- 2026-06-23: `mobile/App.tsx` agrega feedback inmediato para los botones de
  captura manual y captura continua: estado “Boton recibido”, texto de botón en
  progreso, bloqueo contra doble toque, opacidad/escala al presionar y estado
  accesible `disabled` con etiqueta igual al texto visible del botón.
- 2026-06-23: la política GPS móvil ahora entrega de forma degradada el mejor
  fix entre 25 y 100 metros con `locationQuality=approximate`; mantiene
  `precise` hasta 25 metros y rechaza únicamente ubicaciones mayores a 100
  metros o inexistentes. En el Mi A2 Lite se validaron eventos background de
  64.10 a 68.83 m, persistidos en TimescaleDB y visibles en la API con cola
  local en cero.
- 2026-06-23: la captura GPS móvil usa `BestForNavigation`, solicita ajustes de
  alta precisión en Android, reduce intervalos background y muestra la
  precisión obtenida. La captura manual observa fixes durante 30 segundos:
  entrega inmediatamente al alcanzar 25 metros o menos y, al vencer el plazo,
  conserva el mejor fix utilizable hasta 100 metros.
- 2026-06-23: se revalidó la APK release en un Mi A2 Lite Android 10/API 29
  contra el stack completo. Pasaron captura online, cola offline persistente,
  reinicio, reconexión, background foreground-service, SSE, snapshot, Kafka
  lag cero y analítica Druid.
- 2026-06-23: la aplicación móvil sincroniza inmediatamente después de una
  captura manual y se suscribe a cambios de conectividad mediante NetInfo, sin
  esperar el sondeo periódico al recuperar internet. El worker conserva una
  ejecución pendiente para no perder reconexiones concurrentes.
- 2026-06-22: `docs/requirements-matrix.md` ahora referencia por página y
  sección los requisitos del PDF fuente, incluyendo estado, evidencia y acciones
  que dependen del propietario como publicación del repositorio/video.
- 2026-06-22: `docs/presentation-script.md` se ajustó a nueve minutos y reserva
  dos minutos completos para demostrar contexto, prompts, skills, auditoría y
  trazabilidad del entorno agéntico.
- 2026-06-22: el README incorpora directamente cuatro decisiones donde se
  rechazó un enfoque agéntico inseguro o no escalable y se documenta el
  refactor aplicado.
- 2026-06-22: `README.md` fue reestructurado como guía ejecutable con
  arquitectura, contrato de telemetría, API, configuración, demo, pruebas,
  analítica, infraestructura y limitaciones verificadas.
- 2026-06-22: `docs/load-test-results.md` ahora relaciona métricas con criterios
  de aceptación y documenta cómo repetir y aislar ejecuciones de carga.
- 2026-06-22: `infra/aws` evolucionó de una VPC mínima a un modelo modular de
  despliegue en dos zonas con activación separada de infraestructura y procesos,
  evitando arrancar ECS antes de poblar secretos y publicar imágenes.
- 2026-06-22: `.github/workflows/mobile.yml` ahora ejecuta typecheck y la lane
  Fastlane en pushes a `master`/`main` y pull requests, y publica el APK release
  como artefacto de GitHub Actions durante 14 días.
- 2026-06-22: se completó en un Mi A2 Lite Android 10/API 29 el ciclo físico de
  modo avión, captura local, reinicio, restauración del servicio foreground,
  reconexión y vaciado automático de la cola. TimescaleDB confirmó 8 eventos y
  8 `eventId` distintos para `driver-device`.
- 2026-06-21: se inició la validación física en un Mi A2 Lite Android 10/API 29.
  Se verificaron compilación release, instalación, permisos background, registro
  persistente de TaskManager, foreground service y notificación Android. La
  repetición end-to-end queda pendiente de reinstalar el APK con las
  correcciones detectadas.
- 2026-06-21: se actualizó `mobile/package.json` y `mobile/package-lock.json`
  incrementalmente desde Expo SDK 51 hasta Expo SDK 56, junto con React Native
  0.85, React 19.2, WatermelonDB 0.28, NetInfo 12 y Expo Location 56. La
  auditoría mobile quedó sin vulnerabilidades altas o críticas.
- 2026-06-21: se actualizó `STATUS.md` con coberturas verificadas, estado real de
  Git, correcciones de resiliencia completadas y deuda restante.

### Fixed

- 2026-06-23: `mobile/src/services/syncWorker.ts` drena toda la cola local en
  lotes consecutivos de 100 eventos al recuperar conectividad, en lugar de
  enviar solo el primer lote por ciclo. `mobile/tests/syncWorker.test.cjs`
  cubre el caso de 235 eventos represados y confirma que los fallos de
  transporte conservan la cola para reintento posterior.
- 2026-06-23: `mobile/App.tsx` actualiza el estado operativo cuando el worker
  vacía la cola local; evita que la pantalla conserve “sincronizacion
  pendiente” mientras `Pendientes por sincronizar` ya está en cero.
- 2026-06-23: `mobile/src/adapters/deviceIdentity.ts` hace realmente estable el
  `eventId` usando un hash determinista de `deviceId + occurredAt`. Android
  puede repetir una misma muestra GPS; antes cada repetición incorporaba reloj
  y aleatoriedad, causando conflictos de identidad y DLQ.
- 2026-06-23: `backend/internal/adapters/resilient/telemetry_repository.go`
  excluye `telemetry_identity_conflict` del conteo del circuit breaker. Los
  errores permanentes de datos móviles ya no abren el circuito de TimescaleDB
  ni desvían eventos válidos posteriores a DLQ.
- 2026-06-23: `backend/internal/adapters/kafka/consumer.go` reintenta la
  publicación DLQ cuando Kafka aún está creando el tópico. La prueba física
  reveló que un `Unknown Topic Or Partition` transitorio terminaba el consumidor
  y dejaba telemetría móvil aceptada con lag pendiente.
- 2026-06-23: `tests/smoke/ingestion.sh` amplía a 30 segundos la espera del
  evento SSE. La prueba física con Druid y compilación Android simultáneos
  demostró que el consumidor puede superar 10 segundos bajo presión extrema de
  memoria aunque conserve lag cero e idempotencia.
- 2026-06-23: `mobile/src/services/syncWorker.ts` corrige una carrera donde un
  evento de reconexión recibido durante una sincronización activa podía
  descartarse y retrasar el envío otros 15 segundos.
- 2026-06-22: `tests/smoke/analytics.sh` ahora tolera respuestas HTTP
  transitorias mientras Druid termina de inicializar y reintenta la consulta
  hasta obtener las métricas esperadas o agotar el plazo de validación.
- 2026-06-22: `backend/internal/adapters/kafka/consumer.go` ya no termina ante
  errores transitorios al obtener metadatos o mensajes de Kafka; reintenta con
  backoff y conserva el procesamiento asíncrono sin requerir reiniciar la API.
  `consumer_test.go` reproduce dos fallos de lectura antes de procesar y
  confirmar el evento, validado con `go test -race ./...`.
- 2026-06-22: `mobile/plugins/withLocalApiNetworkSecurity.js` agrega mediante
  Expo prebuild una política Android que mantiene HTTPS por defecto y permite
  HTTP solo para `localhost`/`127.0.0.1`; la APK release volvió a sincronizar en
  el Mi A2 Lite y completó el ciclo modo avión, reinicio y reconexión.
- 2026-06-22: `infra/druid/register-supervisor.sh` reintenta el alta del
  supervisor mientras el Overlord termina de iniciar, evitando fallos
  transitorios HTTP 500 aunque el router ya reporte salud.
- 2026-06-22: los módulos Terraform `network`, `msk` y `ecs-service` ahora
  declaran explícitamente las restricciones de Terraform y AWS provider,
  eliminando los seis hallazgos detectados por TFLint.
- 2026-06-22: `mobile/fastlane/Fastfile` dejó de depender del directorio de
  ejecución interno de Fastlane; usa rutas absolutas para Expo, Gradle y el APK,
  valida el resultado y genera una copia estable para CI.
- 2026-06-22: la pantalla mobile deja de permanecer en `Inicializando`; refleja
  el estado real de la captura y reporta errores de inicialización.
- 2026-06-22: la captura manual limita la espera GPS a 15 segundos, usa una
  ubicación reciente como respaldo y actualiza inmediatamente el contador de la
  cola persistente.
- 2026-06-22: al relanzar la aplicación con una tarea background registrada se
  vuelve a registrar `startLocationUpdatesAsync`, restaurando de forma
  idempotente `LocationTaskService` y su notificación foreground.
- 2026-06-21: la validación física en Android 10 detectó que Expo TaskManager
  programaba un job persistente sin `RECEIVE_BOOT_COMPLETED`. Se agregó el
  permiso en `mobile/app.json` para evitar el crash del proceso al entregar la
  primera ubicación background.
- 2026-06-21: se agregó `mobile/babel.config.js` con decoradores legacy y
  transformaciones coherentes para propiedades y métodos privados en modo
  `loose`; la validación debug había revelado que la tarea headless no podía
  inicializar los modelos WatermelonDB y que React Native requería transformar
  también sus campos privados.
- 2026-06-21: se corrigió la atomicidad de idempotencia en
  `backend/internal/adapters/timescaledb/repository.go`; las colisiones entre
  `eventId` y `vehicleId + occurredAt` ahora revierten la deduplicación y se
  clasifican como conflicto de identidad permanente.
- 2026-06-21: se evitó la eliminación completa de lotes mobile parcialmente
  rechazados. Los adaptadores en `mobile/src/adapters` aplican acknowledgements
  por evento y conservan causa e intentos de los registros rechazados.
- 2026-06-21: se acotó a diez segundos el transporte bulk mobile mediante
  `AbortController`, evitando que una activación background quede bloqueada por
  una conexión sin respuesta.

### Added

- 2026-06-23: se agregó `mobile/src/domain/locationQuality.ts` para mantener la
  clasificación `precise/approximate/unusable` independiente del runtime Expo
  y cubrirla con pruebas unitarias puras.
- 2026-06-23: el portal relaciona la tabla de telemetría con el mapa. Al
  seleccionar una fila, el marcador se resalta, el mapa centra el vehículo y
  abre un popup con identidad, velocidad y coordenadas reales. Vehículos
  superpuestos reciben una separación visual determinista y el mapa informa
  explícitamente cuántos vehículos representa.
- 2026-06-23: se agregó `make realtime-simulation` y
  `tests/functional/realtime-operations.sh` para simular de extremo a extremo
  una app móvil offline que reconecta, transmite una ruta GPS en tiempo real y
  actualiza el tablero con telemetría, alertas, estado final e idempotencia. El
  escenario quedó incorporado al pipeline global de CI.
- 2026-06-23: se agregó `make functional`,
  `tests/functional/web-mobile.sh` y cobertura del worker móvil para validar
  offline, reconexión, rechazos parciales y el recorrido
  mobile bulk → Kafka → TimescaleDB → SSE → portal. CI ejecuta estas pruebas y
  el portal usa build/start de producción para evitar depender de watchers.
- 2026-06-22: se agregaron `docs/ai-audit.md`,
  `docs/requirements-matrix.md` y `docs/presentation-script.md` para entregar
  evidencia de seguridad IA, cobertura funcional y sustentación técnica.
- 2026-06-22: `make demo` y `tests/demo/run.sh` proporcionan un arranque
  reproducible que aplica migraciones, espera readiness, ejecuta el smoke y
  limpia procesos/containers al finalizar.
- 2026-06-22: se agregó `.github/workflows/ci.yml` con validación integral de
  backend, frontend, mobile, Terraform y smoke Compose para cada pull request.
- 2026-06-22: `tests/ci/smoke.sh` levanta dependencias, aplica migraciones,
  inicia la API, espera readiness y ejecuta el recorrido reproducible
  HTTP/Kafka/TimescaleDB/SSE con limpieza garantizada.
- 2026-06-22: se agregaron módulos Terraform para red, ECS Fargate y MSK,
  balanceador HTTPS con ACM, autoscaling, Secrets Manager, CloudWatch, variables
  de release, outputs y documentación en `infra/aws/README.md`.
- 2026-06-22: se añadió `.github/workflows/terraform.yml` para ejecutar formato,
  inicialización, validación y análisis estático con TFLint y reglas AWS.
- 2026-06-22: `docs/12-factor-audit.md` documenta cumplimiento, brechas de
  paridad/migraciones y la transición pendiente desde Kafka plaintext hacia
  TLS/IAM.
- 2026-06-22: se agregaron `mobile/Gemfile`, `mobile/Gemfile.lock` y exclusión
  de `mobile/build/` para fijar Fastlane 2.236.1 y mantener fuera de Git los
  artefactos generados. La lane validada produjo un APK arm64 de 26 MB.
- 2026-06-21: se implementaron los adaptadores Expo Location/TaskManager en
  `mobile/src/adapters/backgroundLocation.ts` y `backgroundTask.ts`, el caso de
  uso de captura continua y el procesador que persiste cada muestra antes de
  ejecutar una sincronización bulk acotada.
- 2026-06-21: se configuraron en `mobile/app.json` los permisos de ubicación en
  segundo plano, background mode de iOS y foreground service de Android.
- 2026-06-21: se definieron en
  `mobile/src/ports/backgroundTelemetry.ts` los contratos para coordinar captura
  GPS y procesamiento de sincronización en segundo plano sin acoplar la
  aplicación a Expo TaskManager.
- 2026-06-21: se agregó un outbox analítico transaccional mediante la migración
  `000004_create_analytics_outbox`, sus puertos, repositorio y dispatcher de
  publicación recuperable hacia Kafka.
- 2026-06-21: se incorporó `kafka_consumer` al reporte de readiness para detectar
  la terminación inesperada del loop de consumo.
- 2026-06-21: se implementó identidad persistente de instalación, generación y
  almacenamiento de `eventId`, migraciones WatermelonDB y transporte bulk
  tipado en la aplicación mobile.
