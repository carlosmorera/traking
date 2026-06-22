# Changelog

## [Unreleased]

### Changed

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
