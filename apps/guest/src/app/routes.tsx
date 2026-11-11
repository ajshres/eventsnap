import { createBrowserRouter, createMemoryRouter, type RouteObject } from "react-router";
import { ClosedPage } from "../pages/ClosedPage";
import { LandingPage } from "../pages/LandingPage";
import { NotFoundPage } from "../pages/NotFoundPage";
import { PinPage } from "../pages/PinPage";
import { ThanksPage } from "../pages/ThanksPage";
import { UploadPage } from "../pages/UploadPage";

export function createAppRouter({ initialEntries }: { initialEntries?: string[] } = {}) {
  const routes: RouteObject[] = [
    { path: "/e/:slug", element: <LandingPage /> },
    { path: "/e/:slug/pin", element: <PinPage /> },
    { path: "/e/:slug/upload", element: <UploadPage /> },
    { path: "/e/:slug/closed", element: <ClosedPage /> },
    { path: "/e/:slug/thanks", element: <ThanksPage /> },
    { path: "*", element: <NotFoundPage /> },
  ];
  return initialEntries ? createMemoryRouter(routes, { initialEntries }) : createBrowserRouter(routes);
}
