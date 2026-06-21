import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { AgentChat } from "./AgentChat";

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
});
