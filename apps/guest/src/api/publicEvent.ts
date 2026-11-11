import { useMutation, useQuery } from "@tanstack/react-query";
import { unwrap, type Schemas } from "@eventsnap/api-client";
import { useApi } from "./client";

export type PublicEvent = Schemas["PublicEvent"];

export function usePublicEvent(slug: string) {
  const api = useApi();
  return useQuery({
    queryKey: ["publicEvent", slug],
    queryFn: async () => unwrap(await api.GET("/api/public/events/{slug}", { params: { path: { slug } } })),
  });
}

export function useStartSession(slug: string) {
  const api = useApi();
  return useMutation({
    mutationFn: async (input: { displayName?: string; pin?: string }) =>
      unwrap(
        await api.POST("/api/public/events/{slug}/session", { params: { path: { slug } }, body: input }),
      ),
  });
}
