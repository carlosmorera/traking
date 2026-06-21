"use client";

import { useEffect, useMemo, useReducer } from "react";
import type { FleetSnapshot, StreamState, TelemetryPoint } from "../lib/types";

type State = {
  status: StreamState;
  points: Record<string, TelemetryPoint>;
  lastEventAt?: string;
};

type Action =
  | { type: "status"; status: StreamState }
  | { type: "telemetry"; point: TelemetryPoint }
  | { type: "snapshot"; points: TelemetryPoint[] };

const initialState: State = {
  status: "connecting",
  points: {}
};

function reducer(state: State, action: Action): State {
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
  const existing = state.points[action.point.vehicleId];
  if (existing && Date.parse(action.point.occurredAt) <= Date.parse(existing.occurredAt)) {
    return state;
  }
  return {
    status: "open",
    points: {
      ...state.points,
      [action.point.vehicleId]: action.point
    },
    lastEventAt: new Date().toISOString()
  };
}

export function useTelemetryStream(apiURL: string) {
  const [state, dispatch] = useReducer(reducer, initialState);

  useEffect(() => {
    const controller = new AbortController();
    const stream = new EventSource(`${apiURL}/api/v1/telemetry/stream`);
    stream.onopen = () => dispatch({ type: "status", status: "open" });
    stream.onerror = () => dispatch({ type: "status", status: "error" });
    stream.addEventListener("telemetry", (event) => {
      try {
        const point = JSON.parse(event.data) as TelemetryPoint;
        dispatch({ type: "telemetry", point });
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

  return { ...state, vehicles };
}
