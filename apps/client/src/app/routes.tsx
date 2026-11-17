import { createBrowserRouter, createMemoryRouter, Navigate, Outlet, type RouteObject } from "react-router";
import { LinkProvider } from "@eventsnap/design-system";
import { RouterLink } from "./RouterLink";
import { RequireAdmin } from "./RequireAdmin";
import { RequireAuth } from "./RequireAuth";
import { AppLayout } from "../organisms/AppLayout";
import { AccountPage } from "../pages/AccountPage";
import { AdminAccountLimitsPage } from "../pages/AdminAccountLimitsPage";
import { AdminAccountsPage } from "../pages/AdminAccountsPage";
import { DashboardPage } from "../pages/DashboardPage";
import { EventPage } from "../pages/EventPage";
import { LimitPage } from "../pages/LimitPage";
import { HealthPage } from "../pages/HealthPage";
import { NewEventPage } from "../pages/NewEventPage";
import { PrintQrPage } from "../pages/PrintQrPage";
import { AuthCallbackPage } from "../pages/AuthCallbackPage";
import { SignInPage } from "../pages/SignInPage";

export function createAppRouter({ devSignIn, initialEntries }: { devSignIn: boolean; initialEntries?: string[] }) {
  const routes: RouteObject[] = [
    {
      element: (
        <LinkProvider component={RouterLink}>
          <Outlet />
        </LinkProvider>
      ),
      children: [
        { path: "/sign-in", element: <SignInPage devSignIn={devSignIn} /> },
        { path: "/auth/callback", element: <AuthCallbackPage /> },
        {
          path: "/",
          element: (
            <RequireAuth>
              <AppLayout />
            </RequireAuth>
          ),
          children: [
            { index: true, element: <DashboardPage /> },
            { path: "account", element: <AccountPage /> },
            { path: "events/new", element: <NewEventPage /> },
            { path: "events/:id", element: <EventPage /> },
            { path: "events/:id/print", element: <PrintQrPage /> },
            {
              path: "admin/accounts",
              element: (
                <RequireAdmin>
                  <AdminAccountsPage />
                </RequireAdmin>
              ),
            },
            {
              path: "admin/accounts/:tenantId",
              element: (
                <RequireAdmin>
                  <AdminAccountLimitsPage />
                </RequireAdmin>
              ),
            },
            { path: "limit-reached", element: <LimitPage /> },
          ],
        },
        { path: "/health", element: <HealthPage /> },
        { path: "*", element: <Navigate to="/" replace /> },
      ],
    },
  ];
  return initialEntries ? createMemoryRouter(routes, { initialEntries }) : createBrowserRouter(routes);
}
