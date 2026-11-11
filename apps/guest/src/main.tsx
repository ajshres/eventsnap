import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
import { RouterProvider } from "react-router";
import { QueryClient } from "@tanstack/react-query";
import "@eventsnap/design-system/styles.css";
import { makeApiClient } from "./api/client";
import { AppProviders } from "./app/AppProviders";
import { createAppRouter } from "./app/routes";
import { getDeviceToken } from "./device";
import { createI18n } from "./i18n";

createRoot(document.getElementById("root")!).render(
  <StrictMode>
    <AppProviders
      apiClient={makeApiClient(() => getDeviceToken())}
      queryClient={new QueryClient()}
      i18n={createI18n()}
    >
      <RouterProvider router={createAppRouter()} />
    </AppProviders>
  </StrictMode>,
);
