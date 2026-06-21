import { MapPin } from "lucide-react";
import type { TelemetryPoint } from "../lib/types";

function position(value: number, min: number, max: number) {
  if (max === min) return 50;
  return Math.min(94, Math.max(6, ((value - min) / (max - min)) * 88 + 6));
}

export function FleetMap({ vehicles }: { vehicles: TelemetryPoint[] }) {
  const latitudes = vehicles.map((vehicle) => vehicle.latitude);
  const longitudes = vehicles.map((vehicle) => vehicle.longitude);
  const minLatitude = Math.min(...latitudes, 4.55);
  const maxLatitude = Math.max(...latitudes, 4.78);
  const minLongitude = Math.min(...longitudes, -74.18);
  const maxLongitude = Math.max(...longitudes, -74.02);

  return (
    <section className="panel map-panel">
      <div className="section-title">
        <MapPin size={18} aria-hidden />
        <h2>Mapa operativo</h2>
      </div>
      <div className="map-surface" aria-label="Mapa de flota">
        <div className="zone zone-a">Bogota Centro</div>
        <div className="zone zone-b">Calle 80</div>
        {vehicles.map((vehicle) => (
          <span
            className={`vehicle-dot ${vehicle.speedKph <= 1 ? "vehicle-dot-idle" : ""}`}
            key={vehicle.vehicleId}
            title={`${vehicle.vehicleId} ${vehicle.speedKph.toFixed(1)} km/h`}
            style={{
              left: `${position(vehicle.longitude, minLongitude, maxLongitude)}%`,
              top: `${100 - position(vehicle.latitude, minLatitude, maxLatitude)}%`
            }}
          />
        ))}
      </div>
    </section>
  );
}
