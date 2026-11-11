import { useQuery } from "@tanstack/react-query";
import { unwrap } from "@eventsnap/api-client";
import { useApi } from "./client";

export function useEvents() {
  const api = useApi();
  return useQuery({
    queryKey: ["events"],
    queryFn: async () => unwrap(await api.GET("/api/events")),
  });
}
