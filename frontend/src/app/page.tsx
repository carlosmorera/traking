"use client";

import { useState } from "react";
import { AgentChat } from "../components/AgentChat";
import { AlertsPanel } from "../components/AlertsPanel";
import { FleetMap } from "../components/FleetMap";
import { FleetSummary } from "../components/FleetSummary";
import { TelemetryTable } from "../components/TelemetryTable";
import { useTelemetryStream } from "../hooks/useTelemetryStream";

const apiURL = process.env.NEXT_PUBLIC_TELEMETRY_API_URL ?? "http://localhost:8080";

export default function Page() {
  const telemetry = useTelemetryStream(apiURL);
  const [selectedVehicleId, setSelectedVehicleId] = useState<string>();

  return (
    <main className="shell">
      <header className="topbar">
        <div>
          <p>FleetOps</p>
          <h1>Monitoreo corporativo</h1>
        </div>
        <span className={`status status-${telemetry.status}`}>{telemetry.status}</span>
      </header>
      <FleetSummary status={telemetry.status} vehicles={telemetry.vehicles} />
      <div className="ops-grid">
        <FleetMap
          vehicles={telemetry.vehicles}
          selectedVehicleId={selectedVehicleId}
          onSelectVehicle={setSelectedVehicleId}
        />
        <div className="side-stack">
          <AlertsPanel alerts={telemetry.alerts} apiURL={apiURL} />
          <AgentChat apiURL={apiURL} />
        </div>
      </div>
      <TelemetryTable
        vehicles={telemetry.vehicles}
        selectedVehicleId={selectedVehicleId}
        onSelectVehicle={setSelectedVehicleId}
      />
    </main>
  );
}
