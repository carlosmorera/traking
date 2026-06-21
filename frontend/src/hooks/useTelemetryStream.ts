"use client";

import { useEffect, useMemo, useReducer } from "react";
import type { FleetAlert, FleetSnapshot, StreamState, TelemetryPoint } from "../lib/types";

export type TelemetryStreamState = {
  status: StreamState;
  points: Record<string, TelemetryPoint>;
  alerts: Record<string, FleetAlert>;
  lastEventAt?: string;
};

export type TelemetryStreamAction =
  | { type: "status"; status: StreamState }
  | { type: "telemetry"; point: TelemetryPoint }
  | { type: "alert"; alert: FleetAlert }
  | { type: "snapshot"; points: TelemetryPoint[] };

export const initialTelemetryState: TelemetryStreamState = {
  status: "connecting",
  points: {},
  alerts: {}
};

export function telemetryReducer(
  state: TelemetryStreamState,
  action: TelemetryStreamAction
): TelemetryStreamState {
  if (action.type === "status") {
    return { ...state, status: action.status };
  }
  if (action.type === "snapshot") {
    const points = { ...state.points };
    for (const point of action.points) {
      const existing = points[point.vehicleId];
      if (!existing || Date.parse(point.occurredAt) > Date.parse(existing.occurredAt)) {
        points[point.vehicleId] = point;
      }
    }
    return { ...state, points };
  }
  if (action.type === "alert") {
    const alerts = {
      ...state.alerts,
      [action.alert.id]: action.alert
    };
    const newest = Object.values(alerts)
      .sort((a, b) => Date.parse(b.occurredAt) - Date.parse(a.occurredAt))
      .slice(0, 50);
    return {
      ...state,
      status: "open",
      alerts: Object.fromEntries(newest.map((alert) => [alert.id, alert])),
      lastEventAt: new Date().toISOString()
    };
  }
  const existing = state.points[action.point.vehicleId];
  if (existing && Date.parse(action.point.occurredAt) <= Date.parse(existing.occurredAt)) {
    return state;
  }
  return {
    status: "open",
    alerts: state.alerts,
    points: {
      ...state.points,
      [action.point.vehicleId]: action.point
    },
    lastEventAt: new Date().toISOString()
  };
}

export function useTelemetryStream(apiURL: string) {
  const [state, dispatch] = useReducer(telemetryReducer, initialTelemetryState);

  useEffect(() => {
    const controller = new AbortController();
    const stream = new EventSource(`${apiURL}/api/v1/telemetry/stream`);
    stream.onopen = () => dispatch({ type: "status", status: "open" });
    stream.onerror = () => dispatch({ type: "status", status: "reconnecting" });
    stream.addEventListener("telemetry", (event) => {
      try {
        const point = JSON.parse(event.data) as TelemetryPoint;
        dispatch({ type: "telemetry", point });
      } catch {
        dispatch({ type: "status", status: "error" });
      }
    });
    stream.addEventListener("alert", (event) => {
      try {
        const alert = JSON.parse(event.data) as FleetAlert;
        dispatch({ type: "alert", alert });
      } catch {
        dispatch({ type: "status", status: "error" });
      }
    });

    void fetch(`${apiURL}/api/v1/vehicles/latest?limit=1000`, {
      signal: controller.signal
    })
      .then((response) => {
        if (!response.ok) throw new Error(`snapshot request failed: ${response.status}`);
        return response.json() as Promise<FleetSnapshot>;
      })
      .then((snapshot) => dispatch({ type: "snapshot", points: snapshot.vehicles }))
      .catch((error: unknown) => {
        if (!(error instanceof DOMException && error.name === "AbortError")) {
          dispatch({ type: "status", status: "error" });
        }
      });

    return () => {
      controller.abort();
      stream.close();
      dispatch({ type: "status", status: "closed" });
    };
  }, [apiURL]);

  const vehicles = useMemo(
    () => Object.values(state.points).sort((a, b) => a.vehicleId.localeCompare(b.vehicleId)),
    [state.points]
  );
  const alerts = useMemo(
    () => Object.values(state.alerts).sort((a, b) => Date.parse(b.occurredAt) - Date.parse(a.occurredAt)),
    [state.alerts]
  );

  return { ...state, vehicles, alerts };
}
