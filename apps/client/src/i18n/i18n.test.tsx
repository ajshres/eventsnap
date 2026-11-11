import { describe, expect, it } from "vitest";
import { render, screen } from "@testing-library/react";
import { I18nextProvider, useTranslation } from "react-i18next";
import { createI18n } from "./index";

function AppName() {
  const { t } = useTranslation();
  return <h1>{t("app.name")}</h1>;
}

describe("client i18n", () => {
  it("translates app.name to EventSnap in English", () => {
    expect(createI18n("en").t("app.name")).toBe("EventSnap");
  });

  it("shows the translated name inside I18nextProvider", () => {
    render(
      <I18nextProvider i18n={createI18n("en")}>
        <AppName />
      </I18nextProvider>,
    );
    expect(screen.getByText("EventSnap")).toBeTruthy();
  });

  it("falls back to English for an unknown language", () => {
    expect(createI18n("xx").t("app.name")).toBe("EventSnap");
  });
});
