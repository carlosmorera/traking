import { Activity, Gauge, Power } from "lucide-react";
import type { StreamState, TelemetryPoint } from "../lib/types";

export function FleetSummary({ status, vehicles }: { status: StreamState; vehicles: TelemetryPoint[] }) {
  const active = vehicles.filter((vehicle) => vehicle.ignitionOn).length;
  const moving = vehicles.filter((vehicle) => vehicle.speedKph > 1).length;
  const averageSpeed = vehicles.length
    ? vehicles.reduce((total, vehicle) => total + vehicle.speedKph, 0) / vehicles.length
    : 0;

  return (
    <section className="summary-grid" aria-label="Resumen de flota">
      <article className="metric">
        <Activity size={18} aria-hidden />
        <span>Conexion</span>
        <strong>{status}</strong>
      </article>
      <article className="metric">
        <Power size={18} aria-hidden />
        <span>Activos</span>
        <strong>{active}/{vehicles.length}</strong>
      </article>
      <article className="metric">
        <Gauge size={18} aria-hidden />
        <span>En movimiento</span>
        <strong>{moving}</strong>
      </article>
      <article className="metric">
        <Gauge size={18} aria-hidden />
        <span>Vel. media</span>
        <strong>{averageSpeed.toFixed(1)} km/h</strong>
      </article>
    </section>
  );
}
