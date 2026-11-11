const KEY = "es.guest.device";
let memoryToken: string | null = null;

function newToken(): string {
  const bytes = crypto.getRandomValues(new Uint8Array(16));
  return Array.from(bytes, (b) => b.toString(16).padStart(2, "0")).join("");
}

/** The guest's anonymous device token: 32 hex chars, kept in storage (in memory when storage is blocked). */
export function getDeviceToken(storage: Storage = localStorage): string {
  try {
    const stored = storage.getItem(KEY);
    if (stored && /^[0-9a-f]{32}$/.test(stored)) return stored;
    const token = memoryToken ?? newToken();
    storage.setItem(KEY, token);
    return token;
  } catch {
    memoryToken ??= newToken();
    return memoryToken;
  }
}
