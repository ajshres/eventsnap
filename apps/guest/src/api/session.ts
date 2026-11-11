import { useQuery } from "@tanstack/react-query";
import { unwrap, type Schemas } from "@eventsnap/api-client";
import { useApi } from "./client";

export type Allowance = Schemas["Allowance"];

/** The device's guest session and remaining allowance. A 403 means there is no session yet. */
export function useGuestSession(slug: string) {
  const api = useApi();
  return useQuery({
    queryKey: ["guestSession", slug],
    queryFn: async () => unwrap(await api.GET("/api/public/events/{slug}/session", { params: { path: { slug } } })),
  });
}
