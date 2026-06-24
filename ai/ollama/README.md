# FleetOps Analytics Agent con Ollama

Este agente local complementa al agente operativo integrado en el backend. Su
propósito es asistir en análisis operacional de flota y métricas de telemetría;
no reemplaza el endpoint `/api/v1/assistant/query` ni ejecuta consultas contra
la base de datos por sí mismo.

Está optimizado para el portátil de validación actual:

- CPU: Intel Core i7-10510U, 4 núcleos / 8 hilos.
- RAM: 15 GiB, con presión alta durante Docker + Android.
- GPU: NVIDIA GeForce MX330, 2 GiB VRAM, detectada por Ollama vía CUDA.
- Disco: limitado; evita modelos mayores a 7B mientras el root esté sobre 90%.

## Rol analítico

El agente debe responder como analista operacional de flotas:

- Estado actual de vehículos, últimos puntos, detenidos y movimiento.
- Zonas críticas, alertas, calidad GPS y consistencia del mapa.
- Distancia recorrida, tiempo detenido, velocidad y conteos por ventana.
- Lag de Kafka/Druid, salud del datasource `vehicle_telemetry_analytics` y
  diferencias entre TimescaleDB, Kafka, Druid y el portal.

Reglas de uso:

- TimescaleDB es la fuente preferida para estado operacional reciente.
- Druid es la fuente preferida para agregados analíticos y métricas por ventana.
- Kafka es la fuente para validar flujo, lag y entrega al menos una vez.
- Si faltan datos, el agente debe pedir evidencia o comandos; no debe inventar
  vehículos, métricas ni resultados.
- No debe proponer SQL destructivo ni SQL libre desde lenguaje natural. Las
  consultas deben ser SELECTs controlados o verificaciones mediante herramientas
  existentes del proyecto.

## Modelo recomendado

Base principal:

```sh
ollama pull qwen2.5-coder:3b
ollama create fleet-ops-local -f ai/ollama/Modelfile.fleet-ops
```

Uso:

```sh
ollama run fleet-ops-local "¿Qué evidencia necesito para validar vehículos detenidos más de 20 minutos en zonas críticas?"
```

## Alternativas

- `qwen2.5-coder:1.5b`: más rápido y liviano, menor calidad para arquitectura.
- `qwen2.5-coder:7b`: mejor razonamiento de código, pero puede presionar RAM,
  swap y disco en este equipo.
- `qwen2.5-coder:14b` o superior: no recomendado para este portátil.

## Prompts de humo

```text
¿Qué vehículos llevan más de 20 minutos detenidos en zonas críticas?
```

```text
Resume distancia recorrida y tiempo detenido por vehículo usando la fuente
analítica correcta.
```

```text
Indica qué validar si Druid muestra lag o métricas inconsistentes frente al
portal web.
```

El agente no tiene acceso automático a archivos del repositorio; cuando se use
desde CLI, incluye fragmentos relevantes o combina su salida con herramientas
locales (`rg`, `sed`, pruebas, logs).
