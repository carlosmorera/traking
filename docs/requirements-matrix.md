# Matriz de requisitos y evidencia

Fecha: 2026-06-22

Fuente: `Prueba Técnica Senior Fullstack - Nivel Ejecutivo.pdf`, 4 páginas.

| ID | Página / sección del PDF | Requisito literal resumido | Estado | Evidencia |
| --- | --- | --- | --- | --- |
| ARQ-01 | p. 1, §1 | Orquestar IA bajo Clean Architecture, DDD y SOLID. | ✅ | Capas `domain`, `ports`, `application`, `adapters`; auditoría en `docs/ai-audit.md`. |
| OWN-01 | p. 1, §2 | Repositorio personal y evaluación centrada en decisiones. | ✅ | `https://github.com/carlosmorera/traking` respondió públicamente el 2026-06-22; decisiones en README/STATUS. |
| TEC-01 | p. 2, §3 | Stack alineado con React/Next.js, React Native, Go, Kafka, TimescaleDB, Druid y AWS. | ✅ | `frontend`, `mobile`, `backend`, Compose, Druid y Terraform AWS. |
| BE-01 | p. 2, §4.A | Ingesta asíncrona mediante bus de eventos. | ✅ | HTTP confirma Kafka; consumidor persiste. `tests/smoke/ingestion.sh`. |
| DATA-01 | p. 2, §4.A | Persistencia especializada para miles de dispositivos. | ✅ | Hypertable TimescaleDB, hash por vehículo, índices y compresión. |
| RES-01 | p. 2, §4.A | Circuit breakers entre dependencias. | ✅ | Breakers independientes, half-open concurrente, retries y healthchecks. |
| AI-01 | p. 3, §4.B | Agente operativo integrado que consulte estado actual en lenguaje natural. | ✅ | LangChain Go opcional, intents tipados y consulta de vehículos detenidos en geocercas críticas. |
| WEB-01 | p. 3, §4.C | SPA reactiva con SSE/WebSockets, mapa, alertas y chat IA. | ✅ | Next.js, MapLibre, SSE tipado, alertas y chat probado con Vitest. |
| MOB-01 | p. 3, §4.D | Mobile offline-first con persistencia local y bulk sync al reconectar. | ✅ | Mi A2 Lite Android 10: cola `0 → 1`, persistió tras reinicio y volvió a `0` al reconectar; TimescaleDB confirmó 2 `eventId` únicos. |
| MOB-02 | p. 3, §4.D | Automatización móvil Fastlane/GitHub Actions. | ✅ | `mobile/fastlane/Fastfile`, workflow mobile y APK release validado. |
| LOAD-01 | p. 3, §4.E | Simular cientos de vehículos, 10% duplicados y 5% errores. | ✅ | k6 con 200 VUs/2 min; 23,800 solicitudes, p95 20.48 ms, 0% fallos inesperados y cero duplicados persistidos. |
| CLOUD-01 | p. 3, §4.E | IaC y ejecución local mediante Docker Compose. | ✅ | Terraform modular validado y Compose con demo/smoke reproducibles. |
| EVA-01 | p. 4, §6 | Auditar/refactorizar código generado para Clean Architecture y resiliencia. | ✅ | Casos explícitos en README y `docs/ai-audit.md`. |
| DEL-01 | p. 4, §7.1 | Repositorio Git con commits estructurados. | ⚠️ Parcial | El repositorio es público y el historial local está estructurado, pero `origin/master` está en `cc6c3b2`; los cambios locales posteriores aún no están publicados. |
| DEL-02 | p. 4, §7.2 | README con ejecución e IaC. | ✅ | Demo, arranque manual, contratos, pruebas, Terraform y límites documentados. |
| DEL-03 | p. 4, §7.3 | Auditoría IA con al menos dos decisiones deficientes y su refactorización. | ✅ | README contiene cuatro decisiones; detalle y evidencia en `docs/ai-audit.md`. |
| DEL-04 | p. 4, §7.4 | Video no listado de 5–10 min con arquitectura, demo y 2 min de aceleración agéntica. | ⚠️ Preparado | `docs/presentation-script.md` define un guion de 9 minutos. La grabación/publicación depende del propietario. |

## Alcance adicional

El proyecto también implementa capacidades no obligatorias de forma literal en
el PDF: idempotencia por `eventId`, DLQ, outbox analítico, Druid, captura GPS
background, readiness por consumidor, CI global y validación física Android.
