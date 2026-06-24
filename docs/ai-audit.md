# Auditoría de IA y agente operativo

Fecha: 2026-06-22

## Objetivo

El agente responde consultas operativas sobre la flota sin permitir que lenguaje
natural o una salida de modelo se conviertan en SQL arbitrario.

## Decisiones donde se corrigió el enfoque agéntico

### 1. SQL libre generado por el modelo

- Propuesta inicial: traducir directamente lenguaje natural a SQL ejecutable.
- Riesgo detectado: prompt injection, acceso fuera de alcance, consultas sin
  límites y dependencia total de la calidad del modelo.
- Refactor aplicado: `AgentPlanner` solo produce intents y filtros tipados;
  `FleetTool` selecciona consultas parametrizadas allow-listed. El modelo no
  recibe un puerto capaz de ejecutar SQL arbitrario.
- Estándar aplicado: arquitectura hexagonal, least privilege y validación en el
  límite de confianza.

### 2. Escritura HTTP directa en TimescaleDB

- Propuesta inicial: validar el request y persistirlo directamente desde el
  handler HTTP.
- Riesgo detectado: acoplamiento temporal, presión directa sobre la base,
  pérdida de buffering y respuesta frágil ante picos.
- Refactor aplicado: HTTP publica en Kafka y responde `202` solo después del
  acknowledgement del broker; un consumidor independiente persiste, deduplica y
  emite SSE.
- Estándar aplicado: arquitectura orientada a eventos, backpressure y
  desacoplamiento de procesos.

### 3. Cola móvil eliminada por respuesta global del lote

- Propuesta inicial: borrar el lote completo cuando el endpoint bulk respondía.
- Riesgo detectado: pérdida de eventos rechazados parcialmente o no
  confirmados.
- Refactor aplicado: acknowledgements por `eventId`; solo se eliminan aceptados
  y se conservan causa/intentos para rechazados.
- Estándar aplicado: entrega al menos una vez e idempotencia.

### 4. Background task como callback React

- Propuesta inicial: iniciar captura continua dentro del ciclo de vida visual.
- Riesgo detectado: Android puede ejecutar la tarea sin montar la UI y perder la
  inicialización de WatermelonDB.
- Refactor aplicado: tarea global TaskManager, runtime independiente y
  restauración idempotente del foreground service al relanzar.
- Estándar aplicado: procesos desechables y separación entre UI y trabajo
  background.

## Decisiones verificables

| Riesgo | Decisión | Evidencia |
| --- | --- | --- |
| Prompt injection y SQL destructivo | El planificador produce intents tipados y las herramientas construyen consultas parametrizadas. | `backend/internal/ports/assistant.go`, `application/operational_agent.go` y pruebas de intent desconocido/inyección. |
| Indisponibilidad del proveedor LLM | El LLM es opcional y está envuelto por un fallback determinista. | `newOperationalAgent` habilita el adaptador solo con API key y modelo; `FallbackPlanner` conserva la demo sin credenciales. |
| Salida no estructurada | Se solicita JSON mode y se validan campos, duración, filtros e intent. | Adaptador LangChain OpenAI-compatible y pruebas de aplicación. |
| Consultas costosas | Las herramientas imponen ventanas temporales y límites de filas; no reciben SQL. | Puertos `AgentPlanner`/`FleetTool` y repositorio TimescaleDB. |
| Exposición de secretos | Credenciales se leen desde variables de entorno; Terraform referencia Secrets Manager. | `.env.example`, `backend/cmd/telemetry-api/main.go`, `infra/aws/main.tf`. |
| Dependencia de una zona hardcodeada | Geocercas activas se persisten y consultan por puerto. | Migración `000003_create_geofences` y adaptador TimescaleDB. |

## Flujo de seguridad

1. El endpoint recibe una consulta de texto.
2. El planner determinista o LLM genera un plan dentro de un conjunto cerrado de
   intents.
3. La aplicación valida el plan.
4. Una herramienta tipada ejecuta una consulta parametrizada.
5. El resultado se transforma a una respuesta operacional; nunca se ejecuta
   texto producido por el modelo.

## Pruebas y evidencia

- Intent válido: respuesta HTTP 200.
- Intent desconocido: respuesta HTTP 400.
- Texto con instrucción `DROP TABLE`: se interpreta únicamente como consulta de
  vehículos detenidos y no altera persistencia.
- Proveedor ausente o inválido: fallback determinista.
- Geocercas: resultados obtenidos desde `geofences`, no desde constantes del
  prompt.

## Límites aceptados

- No existe autenticación ni autorización por usuario/tenant.
- El modelo no genera explicaciones libres basadas en documentos externos.
- No hay evaluación automática de calidad semántica ni trazas de prompts en un
  sistema de observabilidad especializado.
- Antes de producción deben añadirse control de acceso, redacción de datos,
  presupuesto de tokens, métricas por intent y pruebas adversariales continuas.

## Entorno de trabajo agéntico

- `AGENTS.md` fija Clean Architecture, DDD, SOLID, resiliencia y reglas por capa.
- `STACK.md` conserva las decisiones tecnológicas.
- `STATUS.md` funciona como backlog verificable con criterios y evidencia.
- Skills locales aplican auditoría de 12 factores y trazabilidad automática en
  `CHANGELOG.md`.
- El trabajo se divide en contratos, implementación, pruebas reales y
  documentación; no se acepta una sugerencia del agente sin evidencia
  ejecutable proporcional al riesgo.
