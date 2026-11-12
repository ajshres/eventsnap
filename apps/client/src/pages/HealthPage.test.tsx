import { render, screen } from "@testing-library/react";
import { I18nextProvider } from "react-i18next";
import { describe, expect, it, vi } from "vitest";
import { createI18n } from "../i18n";
import { HealthPage } from "./HealthPage";

vi.mock("../api/health", () => ({
  fetchHealth: vi.fn().mockResolvedValue({ env: "local", checks: { database: "ok", storage: "down" } }),
}));

function renderPage() {
  const i18n = createI18n("en");
  render(
    <I18nextProvider i18n={i18n}>
      <HealthPage />
    </I18nextProvider>,
  );
  return i18n;
}

describe("HealthPage", () => {
  it("shows the page heading and then the API health checks", async () => {
    renderPage();

    expect(screen.getByRole("heading", { level: 1, name: "EventSnap client (local)" })).toBeTruthy();
    expect(screen.getByText("Checking...")).toBeTruthy();

    expect(await screen.findByRole("heading", { level: 2, name: "API health (local)" })).toBeTruthy();
    expect(screen.getByText("database")).toBeTruthy();
    expect(screen.getByText("storage")).toBeTruthy();
  });

  it("renders its title, subtitle, local-dev badge and checking state through health.* keys", async () => {
    const i18n = renderPage();
    const keys = ["health.title", "health.subtitle", "health.localBadge", "health.checking"];

    for (const key of keys) {
      expect(i18n.t(key), `${key} is defined in en.json`).not.toBe(key);
      expect(screen.getByText(i18n.t(key)), `${key} is rendered`).toBeTruthy();
    }
    await screen.findByRole("heading", { level: 2 });
  });
});
