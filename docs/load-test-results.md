# Resultado de carga

Fecha: 2026-06-22

## Escenario

- 200 VUs constantes durante 2 minutos.
- 10% aproximado de reintentos duplicados.
- 5% aproximado de payloads invalidos esperados.
- Backend local con Kafka y TimescaleDB en Docker.
- Comando: `make load VEHICLES=200 DURATION=2m`.

## Resultado k6

| Métrica | Resultado | Criterio | Estado |
| --- | ---: | ---: | --- |
| Solicitudes | 23,800 | Informativo | ✅ |
| Throughput | 196.94 req/s | Sostener 200 vehículos | ✅ |
| Checks exitosos | 100% | 100% | ✅ |
| Fallos inesperados | 0% | 0% | ✅ |
| Latencia p95 | 20.48 ms | Menor a 750 ms | ✅ |
| Lag final Kafka | 0 | 0 | ✅ |
| `eventId` duplicados | 0 | 0 | ✅ |

- Solicitudes: 23,800.
- Throughput: 196.94 solicitudes por segundo.
- Checks exitosos: 100%.
- Fallos HTTP inesperados: 0%.
- Latencia promedio: 12.12 ms.
- p90: 16.36 ms.
- p95: 20.48 ms.
- Maximo: 100.04 ms.
- Eventos válidos únicos generados: 20,360.
- Solicitudes duplicadas: 2,237.
- Errores de validación inyectados: 1,203.

## Verificacion posterior

- Consumer group `telemetry-api`: lag 0.
- Vehiculos persistidos durante la ventana: 200.
- Eventos unicos persistidos durante la ventana: 20,360.
- `eventId` duplicados en `vehicle_telemetry`: 0.
- Outbox analítico pendiente al finalizar el drenaje: 0.
- Supervisor Druid: saludable, estado `RUNNING` y lag agregado 0.

La diferencia entre solicitudes y filas corresponde a los errores de validacion
esperados y a los reintentos idempotentes. El escenario actualizado expone
contadores separados de eventos unicos, duplicados y errores inyectados, y
permite aislar futuras ejecuciones mediante `RUN_ID`.

## Reproducción

```sh
make demo
make load VEHICLES=200 DURATION=2m
```

Para comparar dos ejecuciones, define un `RUN_ID` explícito y filtra los eventos
por ese valor en metadata. La prueba no representa capacidad máxima ni sustituye
una validación sobre infraestructura equivalente a producción.
