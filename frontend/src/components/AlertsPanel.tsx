import { Bell } from "lucide-react";
import { FormEvent, useEffect, useState } from "react";
import type { AlertPolicy, FleetAlert } from "../lib/types";

export function AlertsPanel({ alerts, apiURL }: { alerts: FleetAlert[]; apiURL: string }) {
  const [speedLimitKph, setSpeedLimitKph] = useState("30");
  const [status, setStatus] = useState<string | null>(null);

  useEffect(() => {
    let cancelled = false;
    fetch(`${apiURL}/api/v1/settings/alert-policy`)
      .then((response) => {
        if (!response.ok) throw new Error(`No se pudo leer la política (${response.status})`);
        return response.json() as Promise<AlertPolicy>;
      })
      .then((policy) => {
        if (!cancelled) setSpeedLimitKph(String(policy.speedLimitKph));
      })
      .catch((error: unknown) => {
        if (!cancelled) setStatus(error instanceof Error ? error.message : "No se pudo leer la política");
      });
    return () => {
      cancelled = true;
    };
  }, [apiURL]);

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setStatus(null);
    const parsed = Number(speedLimitKph);
    if (!Number.isFinite(parsed) || parsed <= 0 || parsed > 300) {
      setStatus("El límite debe estar entre 1 y 300 km/h");
      return;
    }
    try {
      const response = await fetch(`${apiURL}/api/v1/settings/alert-policy`, {
        method: "PUT",
        headers: { "content-type": "application/json" },
        body: JSON.stringify({ speedLimitKph: parsed })
      });
      const policy = await response.json() as AlertPolicy | { error?: string };
      if (!response.ok) {
        throw new Error("error" in policy && policy.error ? policy.error : `Cambio rechazado (${response.status})`);
      }
      setSpeedLimitKph(String((policy as AlertPolicy).speedLimitKph));
      setStatus(`Límite actualizado a ${(policy as AlertPolicy).speedLimitKph} km/h`);
    } catch (error) {
      setStatus(error instanceof Error ? error.message : "No se pudo actualizar el límite");
    }
  }

  return (
    <section className="panel alerts-panel">
      <div className="section-title">
        <Bell size={18} aria-hidden />
        <h2>Alertas</h2>
      </div>
      <form className="alert-policy-form" onSubmit={submit}>
        <label htmlFor="speed-limit">Límite velocidad</label>
        <div>
          <input
            id="speed-limit"
            min="1"
            max="300"
            step="1"
            type="number"
            value={speedLimitKph}
            onChange={(event) => setSpeedLimitKph(event.target.value)}
          />
          <button type="submit">Aplicar</button>
        </div>
      </form>
      {status ? <p className="policy-status">{status}</p> : null}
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
