import type { PersistedItem, QueuePersistence } from "./uploadQueue";

const ITEMS_KEY = "eventsnap.uploadQueue";
const DB_NAME = "eventsnap-uploads";
const STORE = "files";

function openDb(): Promise<IDBDatabase> {
  return new Promise((resolve, reject) => {
    const req = indexedDB.open(DB_NAME, 1);
    req.onupgradeneeded = () => req.result.createObjectStore(STORE);
    req.onsuccess = () => resolve(req.result);
    req.onerror = () => reject(req.error);
  });
}

function tx<T>(db: IDBDatabase, mode: IDBTransactionMode, op: (s: IDBObjectStore) => IDBRequest): Promise<T> {
  return new Promise((resolve, reject) => {
    const req = op(db.transaction(STORE, mode).objectStore(STORE));
    req.onsuccess = () => resolve(req.result as T);
    req.onerror = () => reject(req.error);
  });
}

/** localStorage for the item list, IndexedDB for blobs; falls back to memory when unavailable. */
export function createLocalPersistence(): QueuePersistence {
  let memItems: PersistedItem[] = [];
  const memFiles = new Map<string, Blob>();
  let dbPromise: Promise<IDBDatabase | undefined> | undefined;
  const db = () => {
    if (!dbPromise) {
      try {
        dbPromise = openDb().catch(() => undefined);
      } catch {
        dbPromise = Promise.resolve(undefined);
      }
    }
    return dbPromise;
  };

  return {
    async load() {
      try {
        const raw = localStorage.getItem(ITEMS_KEY);
        if (raw) return JSON.parse(raw) as PersistedItem[];
      } catch {
        /* fall back to memory */
      }
      return memItems.map((i) => ({ ...i }));
    },
    async save(items) {
      memItems = items.map((i) => ({ ...i }));
      try {
        localStorage.setItem(ITEMS_KEY, JSON.stringify(items));
      } catch {
        /* memory only */
      }
    },
    async getFile(id) {
      const d = await db();
      if (d) {
        try {
          const blob = await tx<Blob | undefined>(d, "readonly", (s) => s.get(id));
          if (blob) return blob;
        } catch {
          /* fall back to memory */
        }
      }
      return memFiles.get(id);
    },
    async putFile(id, blob) {
      const d = await db();
      if (d) {
        try {
          await tx(d, "readwrite", (s) => s.put(blob, id));
          return;
        } catch {
          /* fall back to memory */
        }
      }
      memFiles.set(id, blob);
    },
    async deleteFile(id) {
      memFiles.delete(id);
      const d = await db();
      if (d) {
        try {
          await tx(d, "readwrite", (s) => s.delete(id));
        } catch {
          /* ignore */
        }
      }
    },
  };
}
