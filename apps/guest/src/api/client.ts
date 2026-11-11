import { createContext, createElement, useContext, type ReactNode } from "react";
import { createApiClient } from "@eventsnap/api-client";

export type ApiClient = ReturnType<typeof makeApiClient>;

// Absolute same-origin base: Request() needs an absolute URL outside a browser page (Vite proxies /api in dev).
export function makeApiClient(getDeviceToken: () => string, fetchImpl?: typeof fetch) {
  return createApiClient({
    baseUrl: globalThis.location.origin,
    getDeviceToken,
    ...(fetchImpl ? { fetch: fetchImpl } : {}),
  });
}

const ApiContext = createContext<ApiClient | null>(null);

export function ApiProvider({ client, children }: { client: ApiClient; children: ReactNode }) {
  return createElement(ApiContext.Provider, { value: client }, children);
}

export function useApi(): ApiClient {
  const client = useContext(ApiContext);
  if (!client) throw new Error("useApi must be used inside ApiProvider");
  return client;
}
