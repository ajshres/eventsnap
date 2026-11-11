import { render, screen } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";
import { HealthPage } from "./HealthPage";

vi.mock("../api/health", () => ({
  fetchHealth: vi.fn().mockResolvedValue({ env: "local", checks: { database: "ok", storage: "down" } }),
}));

describe("HealthPage", () => {
  it("shows the page heading and then the API health checks", async () => {
    render(<HealthPage />);

    expect(screen.getByRole("heading", { level: 1, name: "EventSnap client (local)" })).toBeTruthy();
    expect(screen.getByText("Checking...")).toBeTruthy();

    expect(await screen.findByRole("heading", { level: 2, name: "API health (local)" })).toBeTruthy();
    expect(screen.getByText("database")).toBeTruthy();
    expect(screen.getByText("storage")).toBeTruthy();
  });
});
