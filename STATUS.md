# Estado del proyecto: Fleet Monitoring Platform

Ultima actualizacion: 2026-06-23

## Convenciones

- `[ ]` Pendiente
- `[~]` En progreso
- `[x]` Finalizado y verificado
- `[!]` Bloqueado

## Estado general

El proyecto es un MVP funcional con backend, portal web, persistencia de series
de tiempo, Kafka, Druid y aplicacion movil offline-first. Los requisitos
funcionales y técnicos del PDF están implementados y fueron revalidados el
2026-06-22. El cierre del entregable aún requiere publicar los commits locales y
grabar/subir el video no listado de 5 a 10 minutos.

Objetivo de cierre: prueba tecnica solida, reproducible localmente, con LLM
opcional, infraestructura AWS validable sin `terraform apply` y entregables
documentados.

## Evidencias actuales

- [x] `cd backend && go test ./...`
- [x] `cd backend && go test -race -cover ./...`
  - Dominio: 84.3%.
  - Aplicacion: 81.2%.
  - Adaptador Kafka: 18.4%.
  - Adaptador resiliente: 29.4%.
  - Circuit breaker: 95.5%.
  - HTTP: 62.7%.
  - TimescaleDB: 0.0%.
- [x] `cd frontend && npm run build`
- [x] `cd frontend && npm test`
  - 4 pruebas Vitest sobre mezcla SSE/REST, reconexion, deduplicacion de alertas
    y errores HTTP del agente.
- [x] `cd mobile && npm run typecheck`
- [x] `cd mobile && npm test`
  - El worker conserva datos offline, sincroniza al reconectar, aplica
    acknowledgements parciales y registra fallos de transporte.
- [x] `terraform fmt -check -recursive infra/aws`
- [x] `terraform validate` y `tflint --recursive`
- [x] TimescaleDB y Kafka levantan con healthcheck saludable.
- [x] Backend responde `GET /healthz`.
- [x] Frontend responde en `http://localhost:3000`.
- [x] `make smoke` valida HTTP -> Kafka -> TimescaleDB -> SSE y supresion de
  duplicados.
- [x] `make functional` valida app móvil -> bulk HTTP -> Kafka -> TimescaleDB
  -> SSE de telemetría/alerta -> portal Next.js compilado para producción.
- [x] `make realtime-simulation` valida una jornada operativa simulada:
  3 posiciones offline, reconexión bulk, 4 posiciones en vivo, 2 alertas,
  7 eventos únicos, cero duplicados y estado final detenido en el tablero.
- [x] Portal tabla→mapa revalidado con cinco vehículos el 2026-06-23:
  - Cinco filas produjeron cinco features de mapa.
  - Tres vehículos con coordenadas idénticas se separaron visualmente.
  - Seleccionar `veh-map-2` resaltó su fila y mostró su identidad en el mapa.
  - Los datos temporales se eliminaron; telemetría, dedup y outbox quedaron en
    cero y el portal muestra `0 vehículos en mapa`.
- [x] Mi A2 Lite Android 10/API 29 revalidado físicamente el 2026-06-23:
  - APK release compilada e instalada con `vehicleId=mi-a2-lite-physical`.
  - Captura manual online persistida y visible por SSE/snapshot.
  - Dos puntos conservaron cola `2` con Wi-Fi/datos apagados y tras reiniciar
    el proceso; al reconectar la cola volvió a `0`.
  - Captura background se restauró tras `force-stop`/relanzamiento mediante
    `LocationTaskService` foreground y publicó un nuevo punto.
  - Druid procesó 13 eventos físicos con lag 0; no hubo crashes Android.
  - La prueba detectó y corrigió retry DLQ, clasificación del circuit breaker e
    identidad determinista para muestras GPS repetidas.
  - Calidad GPS degradable y revalidada: `precise` hasta 25 m, `approximate`
    entre 25 y 100 m y rechazo únicamente sobre 100 m o sin coordenada.
    Background obtuvo fixes de 64.10 a 68.83 m que llegaron a TimescaleDB y al
    snapshot API con `locationQuality=approximate`; la cola local quedó en cero.
- [x] Mensajes Kafka malformados se verificaron en
  `vehicle.telemetry.dlq.v1` con causa, offset y payload.
- [x] Druid inicia con el perfil `analytics`; los seis servicios permanecieron
  estables y el supervisor analitico proceso el tópico con lag 0.
- [x] k6 se ejecuta mediante una imagen Docker fijada por digest.
- [x] Carga revalidada con 200 VUs/2 min: 23,800 solicitudes, p95 20.48 ms,
  0% fallos inesperados, Kafka lag 0 y 20,360 `eventId` únicos persistidos.
- [~] Repositorio público con historial estructurado.
  - `https://github.com/carlosmorera/traking` es público.
  - `origin/master` permanece en `cc6c3b2`; falta publicar commits y cambios
    locales posteriores.
- [!] Auditoria npm:
  - Frontend: 2 vulnerabilidades moderadas.
  - Mobile: 12 vulnerabilidades moderadas, 0 altas y 0 criticas.

## P0 - Flujo critico y evidencia funcional

### 1. Arquitectura de ingesta Kafka

- [x] Definir contratos hexagonales para productor Kafka e idempotencia.
  - Criterio: los puertos permiten publicar individualmente/en lote y persistir
    un evento exactamente una vez desde la perspectiva de la aplicacion.
  - Evidencia: `TelemetryCommandPublisher`,
    `IdempotentTelemetryRepository` y `go test ./...`.
- [x] Incorporar `eventId` y `schemaVersion` al dominio y contratos HTTP/Kafka.
  - Criterio: nuevos clientes pueden enviar ambos campos y los clientes
    anteriores siguen siendo aceptados mediante valores generados en el borde.
  - Evidencia: identidad legacy determinista, validacion de version y pruebas de
    dominio.
- [x] Implementar productor Kafka para ingesta HTTP.
  - Criterio: `POST /api/v1/telemetry` confirma `202` solo despues de que Kafka
    acepte el mensaje; no escribe directamente en TimescaleDB.
- [x] Implementar publicacion Kafka en lote.
  - Criterio: `/bulk` publica hasta 1000 eventos con resultado por elemento y no
    realiza escrituras directas en TimescaleDB.
- [x] Persistir y emitir SSE exclusivamente desde el consumidor Kafka.
  - Criterio: apagar el consumidor impide nuevas filas y eventos SSE aunque HTTP
    siga aceptando mensajes en Kafka.
- [x] Agregar idempotencia por `eventId`.
  - Criterio: reenviar el mismo evento produce una sola fila y no duplica SSE.
  - Evidencia: una colision entre un nuevo `eventId` y la clave de negocio
    `vehicleId + occurredAt` revierte tambien el registro de deduplicacion y
    se clasifica como error permanente `telemetry_identity_conflict`.
- [x] Agregar outbox transaccional para analitica.
  - Criterio: persistencia y evento analitico se confirman en la misma
    transaccion; una indisponibilidad de Kafka no pierde el evento analitico.
  - Evidencia: migracion 004, dispatcher con reintentos y pruebas unitarias/de
    integracion sobre pendientes y confirmacion de publicacion.
- [x] Agregar DLQ para eventos no procesables.
  - Criterio: JSON invalido o eventos que agotan reintentos llegan a
    `vehicle.telemetry.dlq.v1` con causa y metadatos de origen.
- [x] Agregar retries con backoff exponencial y jitter.
  - Criterio: errores transitorios se reintentan con limite; errores permanentes
    no bloquean indefinidamente una particion.
  - Evidencia: pruebas de tres intentos transitorios y corte inmediato para
    errores permanentes.
- [x] Validar HTTP -> Kafka -> TimescaleDB -> SSE.
  - Criterio: smoke test automatizado demuestra el recorrido completo.
  - Evidencia: `bash tests/smoke/ingestion.sh`.

### 2. Resiliencia y healthchecks

- [x] Corregir circuit breaker con estados closed/open/half-open.
  - Criterio: solo una solicitud de prueba entra durante half-open y existen
    pruebas concurrentes.
  - Evidencia: pruebas concurrentes con una sola sonda y reapertura por fallo.
- [x] Separar breakers por dependencia.
  - Criterio: fallos de lectura no abren el circuito de escritura ni viceversa.
  - Evidencia: breakers independientes y prueba del adaptador resiliente.
- [x] Agregar `/health/live` y `/health/ready`.
  - Criterio: readiness refleja TimescaleDB y Kafka; liveness no depende de
    servicios externos.
  - Evidencia: `200 ready` con ambas dependencias sanas; instancia temporal con
    Kafka inaccesible mantuvo `200 live` y devolvio `503 not_ready`.
- [x] Incluir la salud del consumidor Kafka en readiness.
  - Criterio: una terminacion inesperada del loop consumidor cambia readiness a
    `not_ready`, aunque productor Kafka y TimescaleDB sigan disponibles.
  - Evidencia: `kafka_consumer` implementa `DependencyHealthChecker` y conserva
    el ultimo error de ejecucion.
- [x] Clasificar errores HTTP.
  - Criterio: validacion, indisponibilidad, timeout y conflicto tienen codigos
    estables y status HTTP coherentes.
  - Evidencia: pruebas de validacion, not found, timeout, cancelacion, circuito
    abierto e indisponibilidad.

### 7. Pruebas y carga

- [x] Pruebas unitarias de ingesta, retry, circuit breaker y handlers.
  - Criterio: las rutas criticas tienen pruebas de exito, duplicado, timeout y
    dependencia no disponible.
  - Evidencia: handlers 62.7%, aplicacion 81.2%, adaptador resiliente 29.4% y
    circuit breaker 95.5%.
- [x] Integracion con Kafka y TimescaleDB.
  - Criterio: pruebas reproducibles levantan dependencias aisladas y limpian sus
    datos.
  - Evidencia: `make integration` usa `docker-compose.test.yml`, aplica
    migraciones, ejecuta adaptadores reales y elimina contenedores/volumenes.
- [x] Corregir escenario k6.
  - Criterio: 10% reenvia exactamente el mismo `eventId`; 5% son errores
    esperados y no contaminan la metrica de fallos inesperados.
  - Evidencia: payload previo por VU y metrica `unexpected_failures`.
- [x] Ejecutar carga de 200 vehiculos durante 2 minutos.
  - Criterio: p95 menor a 750 ms, sin perdida de eventos validos y una fila por
    `eventId`.
  - Evidencia: 23,800 solicitudes, 196.94 req/s, p95 20.48 ms, 0% fallos
    inesperados, lag Kafka 0 y 0 `eventId` duplicados.

## P1 - Capacidades completas de la prueba

### 3. Druid y analitica

- [x] Alinear el contrato analitico con los eventos Kafka.
  - Criterio: `distanceMeters` y `stoppedSeconds` son producidos o calculados de
    forma verificable antes de la ingesta.
  - Evidencia: tópico `vehicle.telemetry.analytics.v1`, cálculo Haversine,
    intervalos detenidos limitados a cinco minutos y pruebas unitarias.
- [x] Crear perfil Compose `analytics` de bajo consumo.
  - Criterio: Druid inicia sin terminaciones 137 en el entorno local.
  - Evidencia: seis servicios estables; consumo observado aproximado de 2.2 GiB.
- [x] Automatizar registro del supervisor.
  - Criterio: el datasource se crea mediante comando documentado e idempotente.
  - Evidencia: `make analytics-register` crea el tópico, retira el supervisor
    legado, espera salud y registra `vehicle_telemetry_analytics`.
- [x] Validar consulta analitica.
  - Criterio: Druid devuelve eventos, distancia y tiempo detenido por vehiculo y
    minuto con valores coherentes.
  - Evidencia: `make analytics-smoke` verificó 2 eventos, 15.70 metros y 30.0
    segundos detenidos; supervisor saludable con lag 0.

### 4. Agente operativo

- [x] Consulta parametrizada de vehiculos detenidos.
- [x] Filtrado basico de zonas criticas.
- [x] Definir puertos `AgentPlanner` y `FleetTool`.
  - Criterio: la capa de aplicacion no depende de un proveedor LLM.
  - Evidencia: planes tipados con intents allow-listed y herramientas sin SQL.
- [x] Integrar LLM opcional con fallback determinista.
  - Criterio: la misma demo funciona con y sin credenciales externas.
  - Evidencia: adaptador LangChain OpenAI-compatible en JSON mode; solo se
    habilita con `AGENT_LLM_API_KEY` y `AGENT_LLM_MODEL`.
- [x] Rechazar intents desconocidos y prompt injection.
  - Criterio: ninguna entrada genera SQL libre; hay limites de filas y tiempo.
  - Evidencia: consulta valida `200`, intent desconocido `400`; una instruccion
    `DROP TABLE` incrustada solo produjo el intent `stopped_vehicles`.
- [x] Persistir geocercas.
  - Criterio: las zonas criticas no estan hardcodeadas y se consultan mediante
    un puerto del dominio.
  - Evidencia: migracion 003, semillas idempotentes, restricciones geograficas,
    adaptador TimescaleDB e integracion real. El agente devolvio `Bogota Centro`
    y `Corredor Calle 80` desde la tabla `geofences`.

### 5. Portal web

- [x] Dashboard Next.js con resumen, alertas, SSE y chat.
- [x] Reemplazar mapa CSS por MapLibre con OpenStreetMap.
  - Criterio: posiciones reales se renderizan sobre un mapa navegable.
  - Evidencia: 222 vehiculos hidratados sobre tiles OSM, controles de navegacion,
    reencuadre y popup seguro; Chrome verifico canvas `723x378` en escritorio y
    `322x378` en movil. El histograma de ambas capturas contiene los colores de
    vehiculos en movimiento y detenidos.
- [x] Hidratar estado inicial mediante REST y continuar por SSE.
  - Criterio: al recargar se muestran vehiculos existentes sin esperar eventos.
  - Evidencia: `GET /api/v1/vehicles/latest` con limite 1-1000, consulta
    `DISTINCT ON`, mezcla monotónica por `occurredAt` y validacion Chrome con
    218 vehiculos, filas y marcadores hidratados.
- [x] Agregar eventos SSE tipados y reconexion observable.
  - Criterio: telemetria y alertas tienen tipos separados; la UI comunica
    conexion, reconexion y error sin perder el estado existente.
  - Evidencia: reglas `speeding`/`ignition_off`, eventos `telemetry` y `alert`,
    keepalive, IDs idempotentes y validacion Chrome `open -> reconnecting ->
    open` conservando 220 filas y 2 alertas.
- [x] Manejar errores del agente.
  - Criterio: respuestas no exitosas no se interpretan como una respuesta valida.
  - Evidencia: el chat muestra un mensaje con `role=alert`, conserva la consulta
    y no inserta respuestas invalidas; prueba de componente con respuesta `400`.
- [x] Agregar pruebas de componentes y hook SSE.
  - Criterio: la mezcla inicial, reconexion, alertas y errores del chat tienen
    pruebas automatizadas.
  - Evidencia: `npm test`, 2 archivos y 4 pruebas exitosas con Vitest, jsdom y
    Testing Library.

### 6. Mobile offline-first

- [x] Cola local WatermelonDB y sincronizacion en lote en primer plano.
- [x] Actualizar Expo/React Native y dependencias vulnerables.
  - Criterio: prebuild, typecheck y auditoria no reportan vulnerabilidades altas
    corregibles.
  - Evidencia: Expo SDK 56.0.12, React Native 0.85.3, React 19.2.3,
    WatermelonDB 0.28.0, `npm run typecheck` y `expo prebuild` exitosos;
    `npm audit` reporta 12 vulnerabilidades moderadas y ninguna alta/critica.
  - Observacion: Expo Doctor pasa 20 de 21 verificaciones. La restante es
    metadata de React Native Directory que marca WatermelonDB como no probado
    oficialmente sobre New Architecture; el prebuild con SDK 56 finaliza.
- [x] Agregar identidad persistente de dispositivo y `eventId`.
  - Criterio: reintentos conservan el mismo identificador de evento.
  - Evidencia: identidad de instalacion persistida en WatermelonDB, migracion de
    cola legacy y `eventId` almacenado antes del primer intento de red.
- [x] Implementar captura y sincronizacion en segundo plano.
  - Criterio: la cola continua capturando/sincronizando bajo las restricciones
    documentadas de Android/iOS.
  - Evidencia: tarea global Expo TaskManager, `startLocationUpdatesAsync`,
    servicio foreground Android, background mode iOS, persistencia WatermelonDB
    antes de red y un intento bulk acotado por cada activacion del sistema.
  - Validacion: typecheck y prebuild Android exitosos; el manifiesto generado
    contiene `ACCESS_BACKGROUND_LOCATION`, `FOREGROUND_SERVICE` y
    `FOREGROUND_SERVICE_LOCATION`.
- [x] Soportar acknowledgements parciales.
  - Criterio: solo se eliminan registros confirmados; rechazados conservan causa
    e intentos.
  - Evidencia: adaptadores de cola/transporte aplican resultados por `eventId`;
    aceptados se eliminan y rechazados conservan `lastError` y `syncAttempts`.
- [x] Validar modo avion, reinicio y reconexion en emulador/dispositivo.
  - Evidencia: APK release instalado en un Mi A2 Lite con Android 10/API 29;
    permisos foreground/background, tarea persistente, servicio foreground y
    notificacion verificados.
  - Ciclo fisico: modo avion habilitado mediante Connectivity Service, red
    activa `none`, captura local con cola `1`, cierre y relanzamiento conservando
    el evento y restaurando `LocationTaskService`, salida de modo avion y
    resincronizacion automatica hasta cola `0`.
  - Revalidacion 2026-06-22: instalación limpia de la APK release, captura
    online y ciclo modo avión/reinicio/reconexión; TimescaleDB terminó con 2
    eventos y 2 `eventId` distintos para `driver-device`.
  - Hallazgos corregidos: permiso `RECEIVE_BOOT_COMPLETED`, transformacion Babel
    de modelos WatermelonDB, estado inicial de UI, timeout GPS con respaldo a la
    ultima ubicacion, contador local inmediato, reanudacion idempotente del
    servicio de ubicacion y política Android de red que permite HTTP solo para
    `localhost` durante validación física.
  - Validacion: `npm run typecheck`, `assembleRelease` y revision de logcat sin
    errores fatales, de WatermelonDB o de la tarea background.
- [x] Generar artefacto Android mediante CI/Fastlane.
  - Criterio: una lane reproducible genera el APK release y CI lo conserva como
    artefacto descargable sin publicar en Play Store.
  - Evidencia: `bundle exec fastlane android build_release` ejecutó Expo
    prebuild y `assembleRelease` sobre arm64-v8a, generó
    `build/artifacts/fleet-driver-release.apk` de 26 MB y finalizó correctamente.
    SHA-256 revalidado: `1e99ad1d4da7bcf1c84bf2d33b46b4bdcc4aaecb3ba7a4e6a1877dbffb241e48`.

## P2 - Infraestructura y entrega

### 8. Terraform y CI/CD

- [x] Base Terraform con VPC y log group.
- [x] Workflow mobile de typecheck y artefacto Android.
- [x] Lane Fastlane Android declarada y validada.
- [x] Modelar red, ECS/ALB, MSK, secretos, logs y servicios de datos.
  - Criterio: modulos documentados pasan `terraform validate` y analisis
    estatico sin aplicar infraestructura.
  - Implementado: VPC de dos zonas, subredes públicas/privadas, NAT, ALB HTTPS,
    ECS Fargate con autoscaling, MSK provisionado, Secrets Manager, CloudWatch y
    TimescaleDB externo compatible con hypertables.
  - Evidencia: provider AWS 5.100.0 fijado; `terraform init -backend=false`,
    `terraform validate`, `terraform fmt -check -recursive` y TFLint 0.63.1 con
    ruleset AWS 0.46.0 finalizan sin hallazgos.
- [x] Agregar CI global.
  - Criterio: Go, Next.js, mobile, Terraform y smoke tests Compose se ejecutan
    en pull requests.
  - Evidencia: `.github/workflows/ci.yml` ejecuta pruebas Go con race detector,
    pruebas/build Next.js, typecheck mobile, validación/TFLint Terraform y el
    smoke HTTP -> Kafka -> TimescaleDB -> SSE en Compose.
- [x] Validar Fastlane con artefacto real.
  - Evidencia: Fastlane 2.236.1 fijado mediante Bundler; la lane usa rutas
    absolutas, valida la existencia del APK y lo copia a una ubicación estable.
    GitHub Actions configura Node 20, Java 21 y Ruby 3.3, ejecuta la lane y
    publica el APK durante 14 días.

### 9. Documentacion y entregables

- [x] Inicializar repositorio Git.
- [x] Crear historial de commits estructurado durante la implementacion.
- [x] Completar README con arquitectura, contratos, ejecucion y limitaciones.
  - Evidencia: arquitectura del flujo, componentes, contrato de telemetría,
    API, configuración, pruebas, IaC, CI/CD y deuda de producción documentados.
- [x] Ampliar auditoria de IA con evidencia de decisiones.
  - Evidencia: `docs/ai-audit.md` traza riesgos, mitigaciones, flujo seguro,
    pruebas adversariales y límites aceptados.
- [x] Agregar `make demo` y smoke test reproducible.
  - Evidencia: `DEMO_HOLD=0 make demo` levantó dependencias, aplicó las cuatro
    migraciones, inició API/portal y validó HTTP -> Kafka -> TimescaleDB -> SSE.
- [x] Documentar resultados de carga y matriz de requisitos del PDF.
  - Evidencia: `docs/load-test-results.md` incluye métricas, criterios y
    reproducción; `docs/requirements-matrix.md` enlaza cada requisito de las
    páginas 1–4 del PDF con código, pruebas y estado.
- [x] Preparar guion de sustentacion de 5 a 10 minutos.
  - Evidencia: `docs/presentation-script.md` define una demostración de nueve
    minutos con arquitectura, portal, mobile, IA, carga, IaC y límites.
- [ ] Grabar y publicar el video no listado.
- [ ] Confirmar commits finales y sincronizar `origin/master`.

## Decisiones

- El objetivo es una prueba tecnica solida, no una plataforma corporativa lista
  para produccion.
- El LLM sera opcional y tendra fallback determinista.
- Terraform se validara estaticamente; no se ejecutara `terraform apply`.
- Kafka sera la frontera asincrona principal: HTTP publica, el consumidor
  persiste y SSE se emite despues de persistir.
- La idempotencia se basara en `eventId`; `vehicleId + occurredAt` se conservara
  como compatibilidad y restriccion de negocio.

## Riesgos y deuda aceptada

- Autenticacion, autorizacion y aislamiento multi-tenant quedan fuera del alcance
  principal y deben documentarse como evolucion.
- Alta disponibilidad, SLO, autoscaling y despliegue AWS real no forman parte del
  criterio de cierre.
- Las restricciones de background execution de iOS pueden impedir captura
  continua: el sistema puede espaciar o suspender actualizaciones por bateria,
  movimiento o cierre forzado. Android requiere notificacion persistente y
  algunos fabricantes aplican restricciones adicionales de ahorro de bateria.
- WatermelonDB 0.28 declara soporte para React Native 0.74+, pero React Native
  Directory aun no lo marca como probado sobre New Architecture. `expo
  prebuild`, `assembleRelease` y la ejecucion fisica funcionan con Expo SDK 56;
  falta trasladar esta validacion a CI.
- El outbox analitico entrega al menos una vez. Una caida entre la confirmacion
  de Kafka y el marcado `published_at` puede republicar el mismo `eventId`;
  Druid debe tratar esa identidad como clave de reconciliacion.
