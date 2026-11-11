import createClient from "openapi-fetch";
import type { components, paths } from "./schema";

export type { paths, components } from "./schema";
export type Schemas = components["schemas"];

export interface ApiClientOptions {
  baseUrl: string;
  getToken?: () => string | null | undefined;
  getDeviceToken?: () => string | null | undefined;
  fetch?: typeof globalThis.fetch;
}

export class ApiError extends Error {
  status: number;
  code: string;
  attemptsLeft?: number;
  constructor(status: number, code: string, message: string, attemptsLeft?: number) {
    super(message);
    this.name = "ApiError";
    this.status = status;
    this.code = code;
    this.attemptsLeft = attemptsLeft;
  }
}

export function createApiClient({ baseUrl, getToken, getDeviceToken, fetch }: ApiClientOptions) {
  const client = createClient<paths>({ baseUrl, ...(fetch ? { fetch } : {}) });
  client.use({
    onRequest({ request }) {
      const token = getToken?.();
      if (token) request.headers.set("Authorization", `Bearer ${token}`);
      const device = getDeviceToken?.();
      if (device) request.headers.set("X-Device-Token", device);
      return request;
    },
  });
  return client;
}

export function unwrap<T>(result: { data?: T; error?: unknown; response: Response }): T {
  if (result.error !== undefined || !result.response.ok) {
    const body = (result.error ?? {}) as { code?: string; message?: string; attemptsLeft?: unknown };
    throw new ApiError(
      result.response.status,
      body.code ?? "unknown_error",
      body.message ?? result.response.statusText,
      typeof body.attemptsLeft === "number" ? body.attemptsLeft : undefined,
    );
  }
  return result.data as T;
}
