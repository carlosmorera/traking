---
name: generate-changelog
description: Genera y anexa un registro de trazabilidad en el archivo CHANGELOG.md del proyecto después de realizar modificaciones en el código. Úsalo automáticamente al terminar de escribir código, o cuando el usuario pida "documentar cambios", "actualizar changelog" o "registrar trazabilidad".
---

## Contexto
El objetivo de este skill es mantener un historial cronológico y estructurado de todas las modificaciones realizadas por el agente en el repositorio. Actúa como una bitácora técnica para asegurar la trazabilidad de qué se cambió, dónde y por qué.

## Reglas de Ejecución
1. **Verificación del Archivo:** Busca el archivo `CHANGELOG.md` en la raíz del proyecto. Si no existe, inicialízalo con el título `# Changelog` y una sección `## [Unreleased]`.
2. **Ubicación de la Entrada:** Inserta siempre los nuevos registros inmediatamente debajo de la sección `## [Unreleased]` (o equivalente), sin alterar el historial de versiones anteriores.
3. **Estructura del Registro:**
   - Escribe la fecha actual en formato `YYYY-MM-DD`.
   - Clasifica los cambios usando etiquetas estándar: `### Added` (nuevas características), `### Changed` (cambios en funcionalidad existente), `### Fixed` (corrección de errores), `### Refactored` (mejoras de código sin cambio de comportamiento).
4. **Nivel de Detalle (General):**
   - Incluye una lista en viñetas (`-`) explicando el propósito general del cambio.
   - Menciona los nombres de los archivos, módulos o componentes principales que fueron alterados.
   - Mantén el lenguaje técnico, directo y enfocado en el "qué" y el "por qué".

## Outputs Esperados
- La modificación directa y silenciosa del archivo `CHANGELOG.md` agregando la nueva entrada.
- Una única respuesta de confirmación en el chat con el formato: 
  "✅ **Trazabilidad registrada en CHANGELOG.md:** *[Resumen de 1 línea de lo documentado]*"