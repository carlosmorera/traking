import { fireEvent, render, screen } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";
import { TelemetryTable } from "../../../src/components/TelemetryTable";
import type { TelemetryPoint } from "../../../src/lib/types";

function point(vehicleId: string): TelemetryPoint {
  return {
    eventId: `evt-${vehicleId}`,
    schemaVersion: 1,
    vehicleId,
    occurredAt: "2026-06-23T12:00:00Z",
    latitude: 4.62,
    longitude: -74.08,
    speedKph: 10,
    headingDegrees: 90,
    ignitionOn: true,
    source: "test",
    receivedAt: "2026-06-23T12:00:00Z",
    metadata: {}
  };
}

describe("TelemetryTable", () => {
  it("selects a vehicle row and exposes the selected state", () => {
    const onSelectVehicle = vi.fn();
    const { rerender } = render(
      <TelemetryTable
        vehicles={[point("veh-1"), point("veh-2")]}
        onSelectVehicle={onSelectVehicle}
      />
    );

    fireEvent.click(screen.getByText("veh-2"));
    expect(onSelectVehicle).toHaveBeenCalledWith("veh-2");

    rerender(
      <TelemetryTable
        vehicles={[point("veh-1"), point("veh-2")]}
        selectedVehicleId="veh-2"
        onSelectVehicle={onSelectVehicle}
      />
    );
    expect(screen.getByText("veh-2").closest("tr")?.getAttribute("aria-selected")).toBe("true");
  });
});
