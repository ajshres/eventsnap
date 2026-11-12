import { useInfiniteQuery, useMutation, useQueryClient } from "@tanstack/react-query";
import { unwrap, type Schemas } from "@eventsnap/api-client";
import { useApi } from "./client";

export type UploadKind = "all" | "photo" | "video";

export function useEventUploads(eventId: string, kind: UploadKind) {
  const api = useApi();
  return useInfiniteQuery({
    queryKey: ["event", eventId, "uploads", kind],
    initialPageParam: undefined as string | undefined,
    queryFn: async ({ pageParam }) =>
      unwrap(
        await api.GET("/api/events/{eventId}/uploads", {
          params: {
            path: { eventId },
            query: {
              ...(pageParam !== undefined ? { cursor: pageParam } : {}),
              ...(kind !== "all" ? { kind } : {}),
            },
          },
        }),
      ),
    getNextPageParam: (lastPage) => lastPage.nextCursor,
  });
}

function useInvalidateUploads(eventId: string) {
  const queryClient = useQueryClient();
  return async () => {
    // exact: the event key is a prefix of the uploads keys, so match it exactly to refetch each query once.
    await Promise.all([
      queryClient.invalidateQueries({ queryKey: ["event", eventId, "uploads"] }),
      queryClient.invalidateQueries({ queryKey: ["event", eventId], exact: true }),
    ]);
  };
}

export function useSetUploadHidden(eventId: string) {
  const api = useApi();
  const invalidate = useInvalidateUploads(eventId);
  return useMutation({
    mutationFn: async ({ uploadId, hidden }: { uploadId: string; hidden: boolean }) =>
      unwrap(
        await api.PATCH("/api/events/{eventId}/uploads/{uploadId}", {
          params: { path: { eventId, uploadId } },
          body: { hidden },
        }),
      ) as Schemas["GalleryUpload"],
    onSuccess: () => invalidate(),
  });
}

export function useDeleteUpload(eventId: string) {
  const api = useApi();
  const invalidate = useInvalidateUploads(eventId);
  return useMutation({
    mutationFn: async (uploadId: string) => {
      unwrap(
        await api.DELETE("/api/events/{eventId}/uploads/{uploadId}", {
          params: { path: { eventId, uploadId } },
        }),
      );
    },
    onSuccess: () => invalidate(),
  });
}

export function useUploadDownload(eventId: string) {
  const api = useApi();
  return useMutation({
    mutationFn: async (uploadId: string) => {
      const { url } = unwrap(
        await api.GET("/api/events/{eventId}/uploads/{uploadId}/download", {
          params: { path: { eventId, uploadId } },
        }),
      );
      // The signed URL is never logged or stored; it is only handed to the browser.
      globalThis.location.assign(url);
    },
  });
}
