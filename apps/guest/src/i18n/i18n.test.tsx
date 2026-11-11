import { afterEach, describe, expect, it, vi } from "vitest";
import { render, screen } from "@testing-library/react";
import { I18nextProvider, useTranslation } from "react-i18next";
import { createI18n } from "./index";

const NEPALI_NAME = "इभेन्टस्न्याप";

function AppName() {
  const { t } = useTranslation();
  return <h1>{t("app.name")}</h1>;
}

describe("guest i18n", () => {
  afterEach(() => {
    vi.unstubAllGlobals();
  });

  it("gives EventSnap for app.name in English", () => {
    expect(createI18n("en").t("app.name")).toBe("EventSnap");
  });

  it("gives the Nepali product name for app.name in Nepali", () => {
    expect(createI18n("ne").t("app.name")).toBe(NEPALI_NAME);
  });

  it("picks Nepali from navigator.language ne-NP when no language is given", () => {
    vi.stubGlobal("navigator", { ...navigator, language: "ne-NP", languages: ["ne-NP"] });
    expect(createI18n().t("app.name")).toBe(NEPALI_NAME);
  });

  it("falls back to English for an unsupported navigator.language", () => {
    vi.stubGlobal("navigator", { ...navigator, language: "fr-FR", languages: ["fr-FR"] });
    expect(createI18n().t("app.name")).toBe("EventSnap");
  });

  it("shows the translated name inside I18nextProvider", () => {
    render(
      <I18nextProvider i18n={createI18n("ne")}>
        <AppName />
      </I18nextProvider>,
    );
    expect(screen.getByText(NEPALI_NAME)).toBeTruthy();
  });
});
