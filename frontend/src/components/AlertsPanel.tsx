import { Bell } from "lucide-react";
import type { FleetAlert } from "../lib/types";

export function AlertsPanel({ alerts }: { alerts: FleetAlert[] }) {
  return (
    <section className="panel alerts-panel">
      <div className="section-title">
        <Bell size={18} aria-hidden />
        <h2>Alertas</h2>
      </div>
      <div className="alert-list">
        {alerts.slice(0, 6).map((alert) => (
          <article className={`alert-row alert-${alert.severity}`} key={alert.id}>
            <strong>{alert.vehicleId}</strong>
            <span>{alert.message}</span>
          </article>
        ))}
        {alerts.length === 0 ? <p className="empty">Sin alertas activas</p> : null}
      </div>
    </section>
  );
}
