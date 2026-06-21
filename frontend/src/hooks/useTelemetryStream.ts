"use client";

import { useEffect, useMemo, useReducer } from "react";
import type { StreamState, TelemetryPoint } from "../lib/types";

type State = {
  status: StreamState;
  points: Record<string, TelemetryPoint>;
  lastEventAt?: string;
};

type Action =
  | { type: "status"; status: StreamState }
  | { type: "telemetry"; point: TelemetryPoint };

const initialState: State = {
  status: "connecting",
  points: {}
};

function reducer(state: State, action: Action): State {
  if (action.type === "status") {
    return { ...state, status: action.status };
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
    const stream = new EventSource(`${apiURL}/api/v1/telemetry/stream`);
    stream.onopen = () => dispatch({ type: "status", status: "open" });
    stream.onerror = () => dispatch({ type: "status", status: "error" });
    stream.addEventListener("telemetry", (event) => {
      const point = JSON.parse(event.data) as TelemetryPoint;
      dispatch({ type: "telemetry", point });
    });

    return () => {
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
