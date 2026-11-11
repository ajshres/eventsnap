const KEY = "es.client.token";

export type Session = ReturnType<typeof createSession>;

export function createSession(storage: Storage = localStorage) {
  const listeners = new Set<() => void>();
  const notify = () => listeners.forEach((fn) => fn());
  return {
    getToken: (): string | null => storage.getItem(KEY),
    signIn(token: string) {
      storage.setItem(KEY, token);
      notify();
    },
    signOut() {
      storage.removeItem(KEY);
      notify();
    },
    subscribe(fn: () => void) {
      listeners.add(fn);
      return () => void listeners.delete(fn);
    },
  };
}
