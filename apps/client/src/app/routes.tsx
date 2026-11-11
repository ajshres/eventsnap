import { createBrowserRouter, createMemoryRouter, Navigate, type RouteObject } from "react-router";
import { RequireAuth } from "./RequireAuth";
import { AppLayout } from "../organisms/AppLayout";
import { DashboardPage } from "../pages/DashboardPage";
import { HealthPage } from "../pages/HealthPage";
import { SignInPage } from "../pages/SignInPage";

export function createAppRouter({ devSignIn, initialEntries }: { devSignIn: boolean; initialEntries?: string[] }) {
  const routes: RouteObject[] = [
    { path: "/sign-in", element: <SignInPage devSignIn={devSignIn} /> },
    {
      path: "/",
      element: (
        <RequireAuth>
          <AppLayout />
        </RequireAuth>
      ),
      children: [{ index: true, element: <DashboardPage /> }],
    },
    { path: "/health", element: <HealthPage /> },
    { path: "*", element: <Navigate to="/" replace /> },
  ];
  return initialEntries ? createMemoryRouter(routes, { initialEntries }) : createBrowserRouter(routes);
}
