import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { AgentChat } from "../../../src/components/AgentChat";

afterEach(() => {
  vi.restoreAllMocks();
});

describe("AgentChat", () => {
  it("renders API errors instead of treating them as answers", async () => {
    vi.spyOn(globalThis, "fetch").mockResolvedValue(new Response(
      JSON.stringify({ error: "unsupported agent intent" }),
      { status: 400, headers: { "content-type": "application/json" } }
    ));
    render(<AgentChat apiURL="http://api.test" />);

    fireEvent.change(screen.getByLabelText("Pregunta para el agente operativo"), {
      target: { value: "Consumo de combustible" }
    });
    fireEvent.click(screen.getByLabelText("Consultar agente"));

    await waitFor(() => {
      expect(screen.getByRole("alert").textContent).toContain("unsupported agent intent");
    });
  });

  it("renders analytics summaries returned by the agent", async () => {
    vi.spyOn(globalThis, "fetch").mockResolvedValue(new Response(
      JSON.stringify({
        question: "distancia",
        answer: "Encontré métricas analíticas para 1 vehículos.",
        intent: "fleet_analytics_summary",
        generatedAt: "2026-06-23T20:00:00Z",
        vehicles: [],
        analytics: [{
          vehicleId: "veh-1",
          events: 2,
          distanceMeters: 15.7,
          stoppedSeconds: 30,
          maxSpeedKph: 42
        }]
      }),
      { status: 200, headers: { "content-type": "application/json" } }
    ));
    render(<AgentChat apiURL="http://api.test" />);

    fireEvent.change(screen.getByLabelText("Pregunta para el agente operativo"), {
      target: { value: "Distancia recorrida" }
    });
    fireEvent.click(screen.getByLabelText("Consultar agente"));

    await waitFor(() => {
      expect(screen.getByText(/veh-1 · 2 eventos · 15.70 m · 30.0 s detenido/)).toBeTruthy();
    });
  });

  it("renders speeding vehicles returned by the agent", async () => {
    vi.spyOn(globalThis, "fetch").mockResolvedValue(new Response(
      JSON.stringify({
        question: "exceso de velocidad",
        answer: "Encontré 1 vehículos con exceso de velocidad.",
        intent: "speeding_vehicles",
        generatedAt: "2026-06-23T20:00:00Z",
        vehicles: [],
        speeding: [{
          vehicleId: "veh-fast",
          latitude: 4.62,
          longitude: -74.08,
          speedKph: 96,
          occurredAt: "2026-06-23T20:00:00Z",
          eventId: "evt-fast"
        }]
      }),
      { status: 200, headers: { "content-type": "application/json" } }
    ));
    render(<AgentChat apiURL="http://api.test" />);

    fireEvent.change(screen.getByLabelText("Pregunta para el agente operativo"), {
      target: { value: "Vehículos con exceso de velocidad" }
    });
    fireEvent.click(screen.getByLabelText("Consultar agente"));

    await waitFor(() => {
      expect(screen.getByText(/veh-fast · 96.0 km\/h/)).toBeTruthy();
    });
  });

  it("renders low speed vehicles returned by the agent", async () => {
    vi.spyOn(globalThis, "fetch").mockResolvedValue(new Response(
      JSON.stringify({
        question: "menos de 10 km",
        answer: "Encontré 1 vehículos transitando a menos de 10.0 km/h.",
        intent: "low_speed_vehicles",
        generatedAt: "2026-06-23T20:00:00Z",
        vehicles: [],
        lowSpeed: [{
          vehicleId: "veh-slow",
          latitude: 4.62,
          longitude: -74.08,
          speedKph: 6.5,
          occurredAt: "2026-06-23T20:00:00Z",
          eventId: "evt-slow"
        }]
      }),
      { status: 200, headers: { "content-type": "application/json" } }
    ));
    render(<AgentChat apiURL="http://api.test" />);

    fireEvent.change(screen.getByLabelText("Pregunta para el agente operativo"), {
      target: { value: "Vehiculos que transiten a menos de 10 km" }
    });
    fireEvent.click(screen.getByLabelText("Consultar agente"));

    await waitFor(() => {
      expect(screen.getByText(/veh-slow · 6.5 km\/h/)).toBeTruthy();
    });
  });
});
