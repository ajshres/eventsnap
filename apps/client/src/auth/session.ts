const KEY = "es.client.token";

/** What the app needs from a session; the OIDC-only and dev-only members are optional. */
export type Session = {
  getToken: () => string | null;
  subscribe: (fn: () => void) => () => void;
  signOut: () => void | Promise<void>;
  /** True while a stored sign-in is still being read; absent means never. */
  isRestoring?: () => boolean;
  /** Forget the local sign-in without logging out at the provider. Defaults to signOut. */
  clear?: () => void | Promise<void>;
  signIn?: (token: string) => void;
  signInWith?: (id: OidcProviderId) => Promise<void>;
  completeSignIn?: () => Promise<void>;
};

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

export type OidcProviderId = "google" | "facebook" | "microsoft";

const IDENTITY_PROVIDER: Record<OidcProviderId, string> = {
  google: "Google",
  facebook: "Facebook",
  microsoft: "Outlook",
};

/** The slice of oidc-client-ts's UserManager the session uses. */
export type OidcUserManager = {
  signinRedirect(args: { extraQueryParams: Record<string, string> }): Promise<void>;
  signinRedirectCallback(): Promise<unknown>;
  getUser(): Promise<OidcUser | null>;
  removeUser(): Promise<void>;
  signoutRedirect(): Promise<void>;
  events: {
    addUserLoaded(fn: (user: OidcUser) => void): void;
    addUserUnloaded(fn: () => void): void;
  };
};
type OidcUser = { id_token?: string; expired?: boolean };

export function createOidcSession(userManager: OidcUserManager) {
  let user: OidcUser | null = null;
  let restoring = true;
  let changed = false;
  const listeners = new Set<() => void>();
  const notify = () => listeners.forEach((fn) => fn());
  const setUser = (next: OidcUser | null) => {
    changed = true;
    user = next;
    notify();
  };
  userManager.events.addUserLoaded(setUser);
  userManager.events.addUserUnloaded(() => setUser(null));
  void userManager
    .getUser()
    .catch(() => null)
    .then((stored) => {
      restoring = false;
      if (stored && !changed) setUser(stored);
      else notify();
    });
  return {
    getToken: (): string | null => (user && !user.expired ? (user.id_token ?? null) : null),
    isRestoring: () => restoring,
    subscribe(fn: () => void) {
      listeners.add(fn);
      return () => void listeners.delete(fn);
    },
    signInWith: (id: OidcProviderId) =>
      userManager.signinRedirect({ extraQueryParams: { identity_provider: IDENTITY_PROVIDER[id] } }),
    async completeSignIn() {
      setUser((await userManager.signinRedirectCallback()) as OidcUser);
    },
    /** Forget the local user only (no provider logout). */
    async clear() {
      await userManager.removeUser();
      setUser(null);
    },
    async signOut() {
      await userManager.removeUser();
      setUser(null);
      try {
        await userManager.signoutRedirect();
      } catch {
        globalThis.location.assign("/sign-in");
      }
    },
  };
}

type OidcSession = ReturnType<typeof createOidcSession>;

/** Dev builds: a dev token, if set, wins; otherwise the OIDC session. */
export function createCombinedSession(dev: ReturnType<typeof createSession>, oidc: OidcSession): Session {
  return {
    getToken: () => dev.getToken() ?? oidc.getToken(),
    subscribe(fn) {
      const offs = [dev.subscribe(fn), oidc.subscribe(fn)];
      return () => offs.forEach((off) => off());
    },
    isRestoring: () => !dev.getToken() && oidc.isRestoring(),
    signIn: dev.signIn,
    signInWith: oidc.signInWith,
    completeSignIn: oidc.completeSignIn,
    clear: async () => {
      dev.signOut();
      await oidc.clear();
    },
    signOut: async () => {
      if (dev.getToken()) dev.signOut();
      else await oidc.signOut();
    },
  };
}
