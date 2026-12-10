import { createContext, createElement, useContext, useEffect, useMemo, useSyncExternalStore, type ReactNode } from "react";
import { unwrap } from "@eventsnap/api-client";
import { useApi, type ApiClient } from "./client";
import { makeThumbnail } from "./makeThumbnail";
import { createLocalPersistence } from "./localPersistence";
import { xhrStorage } from "./storagePost";
import { createUploadQueue, type QueueApi, type QueueItem, type UploadQueue, type UploadQueueOptions } from "./uploadQueue";

/** Maps the queue's begin/complete onto the generated API client. */
export function createQueueApi(client: ApiClient, slug: string): QueueApi {
  return {
    async begin(input) {
      const t = unwrap(
        await client.POST("/api/public/events/{slug}/uploads", { params: { path: { slug } }, body: input }),
      );
      return {
        uploadId: t.uploadId,
        url: t.url,
        fields: t.fields,
        maxBytes: t.maxBytes,
        ...(t.thumb && { thumb: { url: t.thumb.url, fields: t.thumb.fields, maxBytes: t.thumb.maxBytes } }),
      };
    },
    async complete(uploadId) {
      const u = unwrap(
        await client.POST("/api/public/events/{slug}/uploads/{uploadId}/complete", {
          params: { path: { slug, uploadId } },
        }),
      );
      return { allowance: u.allowance };
    },
  };
}

const restored = new WeakSet<UploadQueue>();

const QueueContext = createContext<UploadQueue | null>(null);

/** Supplies a ready-made queue (tests); without it, useUploadQueue builds the real one. */
export function UploadQueueProvider({ queue, children }: { queue: UploadQueue; children: ReactNode }) {
  return createElement(QueueContext.Provider, { value: queue }, children);
}

const queues = new Map<string, UploadQueue>();

/** One queue per event slug for the page's lifetime, so leaving and returning never starts a second one. */
export function getUploadQueue(slug: string, deps: UploadQueueOptions): UploadQueue {
  let queue = queues.get(slug);
  if (!queue) {
    queue = createUploadQueue(deps);
    queues.set(slug, queue);
    void queue.restore();
  }
  return queue;
}

export function useUploadQueue(slug: string): { queue: UploadQueue; items: readonly QueueItem[] } {
  const injected = useContext(QueueContext);
  const client = useApi();
  const queue = useMemo(
    () =>
      injected ??
      getUploadQueue(slug, {
        api: createQueueApi(client, slug),
        storage: xhrStorage,
        persistence: createLocalPersistence(),
        makeThumbnail,
      }),
    [injected, client, slug],
  );
  const store = useMemo(() => {
    let snap: readonly QueueItem[] = queue.items();
    return {
      subscribe(cb: () => void) {
        snap = queue.items();
        return queue.subscribe((items) => {
          snap = items;
          cb();
        });
      },
      get: () => snap,
    };
  }, [queue]);
  const items = useSyncExternalStore(store.subscribe, store.get);
  useEffect(() => {
    if (!injected) return;
    if (restored.has(injected)) return;
    restored.add(injected);
    void injected.restore();
  }, [injected]);
  return { queue, items };
}
