"use client";

import { Bot, Send } from "lucide-react";
import { FormEvent, useState } from "react";
import type { AgentAnswer } from "../lib/types";

export function AgentChat({ apiURL }: { apiURL: string }) {
  const [question, setQuestion] = useState("Vehículos detenidos más de 20 minutos en zonas críticas");
  const [answer, setAnswer] = useState<AgentAnswer | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [loading, setLoading] = useState(false);

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (!question.trim()) return;
    setLoading(true);
    setError(null);
    try {
      const response = await fetch(`${apiURL}/api/v1/assistant/query`, {
        method: "POST",
        headers: { "content-type": "application/json" },
        body: JSON.stringify({ question })
      });
      const payload = await response.json() as AgentAnswer | { error?: string };
      if (!response.ok) {
        throw new Error("error" in payload && payload.error ? payload.error : `Solicitud rechazada (${response.status})`);
      }
      setAnswer(payload as AgentAnswer);
    } catch (requestError) {
      setAnswer(null);
      setError(requestError instanceof Error ? requestError.message : "No fue posible consultar el agente");
    } finally {
      setLoading(false);
    }
  }

  return (
    <section className="panel chat-panel">
      <div className="section-title">
        <Bot size={18} aria-hidden />
        <h2>Agente operativo</h2>
      </div>
      <form className="chat-form" onSubmit={submit}>
        <input
          value={question}
          onChange={(event) => setQuestion(event.target.value)}
          aria-label="Pregunta para el agente operativo"
          disabled={loading}
        />
        <button type="submit" disabled={loading || !question.trim()} aria-label="Consultar agente">
          <Send size={16} aria-hidden />
        </button>
      </form>
      {error ? <p className="agent-error" role="alert">{error}</p> : null}
      {answer ? (
        <div className="agent-answer">
          <p>{answer.answer}</p>
          {answer.vehicles.map((vehicle) => (
            <span key={vehicle.vehicleId}>{vehicle.vehicleId}{vehicle.criticalZone ? ` · ${vehicle.criticalZone}` : ""}</span>
          ))}
          {answer.analytics?.map((summary) => (
            <span key={summary.vehicleId}>
              {summary.vehicleId} · {summary.events} eventos · {summary.distanceMeters.toFixed(2)} m · {summary.stoppedSeconds.toFixed(1)} s detenido
            </span>
          ))}
          {answer.speeding?.map((vehicle) => (
            <span key={vehicle.eventId}>
              {vehicle.vehicleId} · {vehicle.speedKph.toFixed(1)} km/h · {new Date(vehicle.occurredAt).toLocaleTimeString()}
            </span>
          ))}
          {answer.lowSpeed?.map((vehicle) => (
            <span key={vehicle.eventId}>
              {vehicle.vehicleId} · {vehicle.speedKph.toFixed(1)} km/h · {new Date(vehicle.occurredAt).toLocaleTimeString()}
            </span>
          ))}
        </div>
      ) : null}
    </section>
  );
}
