import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
import { I18nextProvider } from "react-i18next";
import "@eventsnap/design-system/styles.css";
import { App } from "./App";
import { createI18n } from "./i18n";

createRoot(document.getElementById("root")!).render(
  <StrictMode>
    <I18nextProvider i18n={createI18n("en")}>
      <App />
    </I18nextProvider>
  </StrictMode>,
);
