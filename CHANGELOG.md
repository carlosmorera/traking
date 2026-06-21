# Changelog

## [Unreleased]

### Fixed

- 2026-06-21: se corrigió la atomicidad de idempotencia en
  `backend/internal/adapters/timescaledb/repository.go`; las colisiones entre
  `eventId` y `vehicleId + occurredAt` ahora revierten la deduplicación y se
  clasifican como conflicto de identidad permanente.
- 2026-06-21: se evitó la eliminación completa de lotes mobile parcialmente
  rechazados. Los adaptadores en `mobile/src/adapters` aplican acknowledgements
  por evento y conservan causa e intentos de los registros rechazados.

### Added

- 2026-06-21: se agregó un outbox analítico transaccional mediante la migración
  `000004_create_analytics_outbox`, sus puertos, repositorio y dispatcher de
  publicación recuperable hacia Kafka.
- 2026-06-21: se incorporó `kafka_consumer` al reporte de readiness para detectar
  la terminación inesperada del loop de consumo.
- 2026-06-21: se implementó identidad persistente de instalación, generación y
  almacenamiento de `eventId`, migraciones WatermelonDB y transporte bulk
  tipado en la aplicación mobile.

### Changed

- 2026-06-21: se actualizó `STATUS.md` con coberturas verificadas, estado real de
  Git, correcciones de resiliencia completadas y deuda restante.
