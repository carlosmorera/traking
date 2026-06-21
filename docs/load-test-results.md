# Resultado de carga

Fecha: 2026-06-20

## Escenario

- 200 VUs constantes durante 2 minutos.
- 10% aproximado de reintentos duplicados.
- 5% aproximado de payloads invalidos esperados.
- Backend local con Kafka y TimescaleDB en Docker.
- Comando: `make load VEHICLES=200 DURATION=2m`.

## Resultado k6

- Solicitudes: 23,800.
- Throughput: 197.30 solicitudes por segundo.
- Checks exitosos: 100%.
- Fallos HTTP inesperados: 0%.
- Latencia promedio: 11.23 ms.
- p90: 15.82 ms.
- p95: 18.06 ms.
- Maximo: 67.8 ms.

## Verificacion posterior

- Consumer group `telemetry-api`: lag 0.
- Vehiculos persistidos durante la ventana: 200.
- Eventos unicos persistidos durante la ventana: 20,598.
- `eventId` duplicados en `vehicle_telemetry`: 0.

La diferencia entre solicitudes y filas corresponde a los errores de validacion
esperados y a los reintentos idempotentes. El escenario actualizado expone
contadores separados de eventos unicos, duplicados y errores inyectados, y
permite aislar futuras ejecuciones mediante `RUN_ID`.
