import { useEffect, useRef, useState } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { unwrap, type Schemas } from "@eventsnap/api-client";
import { useApi } from "./client";

export function useStartZip(eventId: string) {
  const api = useApi();
  return useMutation({
    mutationFn: async (uploadIds?: string[]) =>
      unwrap(
        await api.POST("/api/events/{eventId}/zip", {
          params: { path: { eventId } },
          ...(uploadIds ? { body: { uploadIds } } : {}),
        }),
      ) as Schemas["ZipJob"],
  });
}

const DEFAULT_RETRY_DELAY_MS = 1000;

export function useZipJob(
  eventId: string,
  jobId?: string,
  initialPollAfterMs?: number,
) {
  const api = useApi();
  const queryClient = useQueryClient();
  const queryKey = ["event", eventId, "zip", jobId];
  return useQuery({
    queryKey,
    enabled: jobId !== undefined,
    retry: 3,
    retryDelay: () =>
      queryClient.getQueryData<Schemas["ZipJob"]>(queryKey)?.pollAfterMs ??
      initialPollAfterMs ??
      DEFAULT_RETRY_DELAY_MS,
    queryFn: async () =>
      unwrap(
        await api.GET("/api/events/{eventId}/zip/{jobId}", {
          params: { path: { eventId, jobId: jobId! } },
        }),
      ) as Schemas["ZipJob"],
    refetchInterval: (query) => {
      const j = query.state.data;
      return !j || j.status === "ready" || j.status === "failed"
        ? false
        : j.pollAfterMs;
    },
  });
}

export type ZipDownloadState =
  | { kind: "idle" }
  | { kind: "preparing"; fileCount: number }
  | { kind: "failed" };

export function useZipDownload(eventId: string) {
  const startZip = useStartZip(eventId);
  const [jobId, setJobId] = useState<string | undefined>();
  const zipJob = useZipJob(eventId, jobId, startZip.data?.pollAfterMs);
  const downloadedJobId = useRef<string | undefined>(undefined);
  const jobStatus = zipJob.data?.status;
  const jobUrl = zipJob.data?.url;

  useEffect(() => {
    if (
      jobId &&
      jobStatus === "ready" &&
      jobUrl &&
      downloadedJobId.current !== jobId
    ) {
      downloadedJobId.current = jobId;
      window.location.assign(jobUrl);
      setJobId(undefined);
    }
  }, [jobId, jobStatus, jobUrl]);

  const hasJob = jobId !== undefined;
  const failed =
    startZip.isError ||
    (hasJob &&
      (jobStatus === "failed" ||
        zipJob.isError ||
        (jobStatus === "ready" && !jobUrl)));
  const preparing = !failed && (startZip.isPending || hasJob);

  const state: ZipDownloadState = failed
    ? { kind: "failed" }
    : preparing
      ? {
          kind: "preparing",
          fileCount: zipJob.data?.fileCount ?? startZip.data?.fileCount ?? 0,
        }
      : { kind: "idle" };

  const lastIds = useRef<string[] | undefined>(undefined);

  const start = (uploadIds?: string[]) => {
    lastIds.current = uploadIds;
    setJobId(undefined);
    startZip.mutate(uploadIds, { onSuccess: (job) => setJobId(job.id) });
  };

  const retry = () => start(lastIds.current);

  return { state, start, retry };
}
