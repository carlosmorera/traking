"use client";

import { Bot, Send } from "lucide-react";
import { FormEvent, useState } from "react";
import type { AgentAnswer } from "../lib/types";

export function AgentChat({ apiURL }: { apiURL: string }) {
  const [question, setQuestion] = useState("Vehículos detenidos más de 20 minutos en zonas críticas");
  const [answer, setAnswer] = useState<AgentAnswer | null>(null);
  const [loading, setLoading] = useState(false);

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setLoading(true);
    try {
      const response = await fetch(`${apiURL}/api/v1/assistant/query`, {
        method: "POST",
        headers: { "content-type": "application/json" },
        body: JSON.stringify({ question })
      });
      setAnswer((await response.json()) as AgentAnswer);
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
        <input value={question} onChange={(event) => setQuestion(event.target.value)} />
        <button type="submit" disabled={loading} aria-label="Consultar agente">
          <Send size={16} aria-hidden />
        </button>
      </form>
      {answer ? (
        <div className="agent-answer">
          <p>{answer.answer}</p>
          {answer.vehicles.map((vehicle) => (
            <span key={vehicle.vehicleId}>{vehicle.vehicleId}{vehicle.criticalZone ? ` · ${vehicle.criticalZone}` : ""}</span>
          ))}
        </div>
      ) : null}
    </section>
  );
}
