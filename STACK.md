- **Backend (Core & Telemetría):** Go (Golang). Enfoque estricto en Arquitectura Hexagonal y concurrencia.

- **Ingesta y Eventos:** Kafka (Modo KRaft local para reducir el consumo de memoria sin Zookeeper).

- **Persistencia (Alta Frecuencia):** TimescaleDB (PostgreSQL optimizado para series de tiempo).

- **Frontend (Portal Corporativo):** Next.js / React. Interfaz altamente reactiva consumiendo Server-Sent Events (SSE) para telemetría en tiempo real.

- **Mobile (Edge / App Conductor):** React Native con enfoque _Offline-First_ apoyado en WatermelonDB para sincronización en bloque.

- **Analítica:** Apache Druid (para consultas OLAP rápidas sobre los datos de telemetría).

- **Agente de IA (Operativo):** `tmc/langchaingo` (LangChain para Go) interactuando con TimescaleDB para responder preguntas en lenguaje natural.

