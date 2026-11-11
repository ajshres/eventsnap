import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
import { QueryClient } from "@tanstack/react-query";
import { RouterProvider } from "react-router";
import "@eventsnap/design-system/styles.css";
import { makeApiClient } from "./api/client";
import { AppProviders } from "./app/AppProviders";
import { createAppRouter } from "./app/routes";
import { createSession } from "./auth/session";
import { createI18n } from "./i18n";

const session = createSession();
const router = createAppRouter({ devSignIn: import.meta.env.DEV });

createRoot(document.getElementById("root")!).render(
  <StrictMode>
    <AppProviders
      session={session}
      apiClient={makeApiClient(session.getToken)}
      queryClient={new QueryClient()}
      i18n={createI18n("en")}
    >
      <RouterProvider router={router} />
    </AppProviders>
  </StrictMode>,
);
