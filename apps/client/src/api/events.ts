import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { unwrap, type Schemas } from "@eventsnap/api-client";
import { useApi } from "./client";

export function useEvents() {
  const api = useApi();
  return useQuery({
    queryKey: ["events"],
    queryFn: async () => unwrap(await api.GET("/api/events")),
  });
}

export function useCreateEvent() {
  const api = useApi();
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (input: Schemas["EventInput"]) => unwrap(await api.POST("/api/events", { body: input })),
    onSuccess: async () => {
      await Promise.all([
        queryClient.invalidateQueries({ queryKey: ["events"] }),
        queryClient.invalidateQueries({ queryKey: ["me"] }),
      ]);
    },
  });
}

export function useEvent(id: string) {
  const api = useApi();
  return useQuery({
    queryKey: ["event", id],
    queryFn: async () => unwrap(await api.GET("/api/events/{eventId}", { params: { path: { eventId: id } } })),
  });
}

function useInvalidateEvent(id: string) {
  const queryClient = useQueryClient();
  return async (extra: string[][] = []) => {
    await Promise.all(
      [["events"], ["event", id], ...extra].map((queryKey) => queryClient.invalidateQueries({ queryKey })),
    );
  };
}

export function useCloseEvent(id: string) {
  const api = useApi();
  const invalidate = useInvalidateEvent(id);
  return useMutation({
    mutationFn: async () => unwrap(await api.POST("/api/events/{eventId}/close", { params: { path: { eventId: id } } })),
    onSuccess: () => invalidate(),
  });
}

export function useReopenEvent(id: string) {
  const api = useApi();
  const invalidate = useInvalidateEvent(id);
  return useMutation({
    mutationFn: async () => unwrap(await api.POST("/api/events/{eventId}/reopen", { params: { path: { eventId: id } } })),
    onSuccess: () => invalidate(),
  });
}

export function useRegenerateLink(id: string) {
  const api = useApi();
  const invalidate = useInvalidateEvent(id);
  return useMutation({
    mutationFn: async () =>
      unwrap(await api.POST("/api/events/{eventId}/regenerate-link", { params: { path: { eventId: id } } })),
    onSuccess: () => invalidate(),
  });
}

export function useDeleteEvent(id: string) {
  const api = useApi();
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async () => {
      unwrap(await api.DELETE("/api/events/{eventId}", { params: { path: { eventId: id } } }));
    },
    onSuccess: async () => {
      queryClient.removeQueries({ queryKey: ["event", id] });
      await Promise.all([
        queryClient.invalidateQueries({ queryKey: ["events"] }),
        queryClient.invalidateQueries({ queryKey: ["me"] }),
      ]);
    },
  });
}
