import { Navigation, RadioTower } from "lucide-react";
import type { TelemetryPoint } from "../lib/types";

type TelemetryTableProps = {
  vehicles: TelemetryPoint[];
  selectedVehicleId?: string;
  onSelectVehicle: (vehicleId: string) => void;
};

export function TelemetryTable({
  vehicles,
  selectedVehicleId,
  onSelectVehicle
}: TelemetryTableProps) {
  return (
    <section className="panel telemetry-panel">
      <div className="section-title">
        <RadioTower size={18} aria-hidden />
        <h2>Telemetria en vivo</h2>
      </div>
      <div className="table-wrap">
        <table>
          <thead>
            <tr>
              <th>Vehiculo</th>
              <th>Conductor</th>
              <th>Velocidad</th>
              <th>Rumbo</th>
              <th>Ignicion</th>
              <th>Ultimo punto</th>
            </tr>
          </thead>
          <tbody>
            {vehicles.map((vehicle) => (
              <tr
                key={vehicle.vehicleId}
                className={vehicle.vehicleId === selectedVehicleId ? "telemetry-row-selected" : undefined}
                onClick={() => onSelectVehicle(vehicle.vehicleId)}
                onKeyDown={(event) => {
                  if (event.key === "Enter" || event.key === " ") {
                    event.preventDefault();
                    onSelectVehicle(vehicle.vehicleId);
                  }
                }}
                tabIndex={0}
                aria-selected={vehicle.vehicleId === selectedVehicleId}
              >
                <td>{vehicle.vehicleId}</td>
                <td>{vehicle.driverId || "Sin asignar"}</td>
                <td>{vehicle.speedKph.toFixed(1)} km/h</td>
                <td className="bearing"><Navigation size={14} aria-hidden /> {vehicle.headingDegrees.toFixed(0)} deg</td>
                <td>{vehicle.ignitionOn ? "Activa" : "Apagada"}</td>
                <td>{new Date(vehicle.occurredAt).toLocaleTimeString()}</td>
              </tr>
            ))}
            {vehicles.length === 0 ? (
              <tr>
                <td colSpan={6} className="empty">Esperando eventos SSE</td>
              </tr>
            ) : null}
          </tbody>
        </table>
      </div>
    </section>
  );
}
