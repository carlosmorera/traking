import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { AlertsPanel } from "../../../src/components/AlertsPanel";

afterEach(() => {
  vi.restoreAllMocks();
});

describe("AlertsPanel", () => {
  it("loads and updates the speed alert limit", async () => {
    const fetchMock = vi.spyOn(globalThis, "fetch")
      .mockResolvedValueOnce(new Response(
        JSON.stringify({ speedLimitKph: 30 }),
        { status: 200, headers: { "content-type": "application/json" } }
      ))
      .mockResolvedValueOnce(new Response(
        JSON.stringify({ speedLimitKph: 45 }),
        { status: 200, headers: { "content-type": "application/json" } }
      ));

    render(<AlertsPanel alerts={[]} apiURL="http://api.test" />);

    const input = await screen.findByLabelText("Límite velocidad") as HTMLInputElement;
    expect(input.value).toBe("30");

    fireEvent.change(input, { target: { value: "45" } });
    fireEvent.click(screen.getByText("Aplicar"));

    await waitFor(() => {
      expect(screen.getByText("Límite actualizado a 45 km/h")).toBeTruthy();
    });
    expect(fetchMock).toHaveBeenLastCalledWith(
      "http://api.test/api/v1/settings/alert-policy",
      expect.objectContaining({
        method: "PUT",
        body: JSON.stringify({ speedLimitKph: 45 })
      })
    );
  });
});
