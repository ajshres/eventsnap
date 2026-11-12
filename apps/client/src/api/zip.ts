import { useMutation, useQuery } from "@tanstack/react-query";
import { unwrap, type Schemas } from "@eventsnap/api-client";
import { useApi } from "./client";

export function useStartZip(eventId: string) {
  const api = useApi();
  return useMutation({
    mutationFn: async () =>
      unwrap(await api.POST("/api/events/{eventId}/zip", { params: { path: { eventId } } })) as Schemas["ZipJob"],
  });
}

export function useZipJob(eventId: string, jobId?: string) {
  const api = useApi();
  return useQuery({
    queryKey: ["event", eventId, "zip", jobId],
    enabled: jobId !== undefined,
    queryFn: async () =>
      unwrap(
        await api.GET("/api/events/{eventId}/zip/{jobId}", {
          params: { path: { eventId, jobId: jobId! } },
        }),
      ) as Schemas["ZipJob"],
    refetchInterval: (query) => {
      const j = query.state.data;
      return !j || j.status === "ready" || j.status === "failed" ? false : j.pollAfterMs;
    },
  });
}
