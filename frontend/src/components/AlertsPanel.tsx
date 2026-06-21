import { Bell } from "lucide-react";
import type { TelemetryPoint } from "../lib/types";

export function AlertsPanel({ vehicles }: { vehicles: TelemetryPoint[] }) {
  const alerts = vehicles
    .filter((vehicle) => vehicle.speedKph <= 1 || !vehicle.ignitionOn || vehicle.speedKph > 90)
    .slice(0, 6);

  return (
    <section className="panel alerts-panel">
      <div className="section-title">
        <Bell size={18} aria-hidden />
        <h2>Alertas</h2>
      </div>
      <div className="alert-list">
        {alerts.map((vehicle) => (
          <article className="alert-row" key={vehicle.vehicleId}>
            <strong>{vehicle.vehicleId}</strong>
            <span>{vehicle.speedKph > 90 ? "Exceso de velocidad" : vehicle.ignitionOn ? "Detenido" : "Ignicion apagada"}</span>
          </article>
        ))}
        {alerts.length === 0 ? <p className="empty">Sin alertas activas</p> : null}
      </div>
    </section>
  );
}
