import { createContext, useContext, useMemo, useSyncExternalStore, type ReactNode } from "react";
import type { OidcProviderId, Session } from "./session";

type Auth = {
  token: string | null;
  restoring: boolean;
  signIn: (token: string) => void;
  signInWith: (id: OidcProviderId) => Promise<void>;
  completeSignIn: () => Promise<void>;
  clear: () => void | Promise<void>;
  signOut: () => void | Promise<void>;
};

const AuthContext = createContext<Auth | null>(null);

export function AuthProvider({ session, children }: { session: Session; children: ReactNode }) {
  const token = useSyncExternalStore(session.subscribe, session.getToken);
  const restoring = useSyncExternalStore(session.subscribe, session.isRestoring ?? (() => false));
  const value = useMemo<Auth>(
    () => ({
      token,
      restoring,
      signIn: (t) => session.signIn?.(t),
      signInWith: async (id) => session.signInWith?.(id),
      completeSignIn: async () => session.completeSignIn?.(),
      clear: () => (session.clear ?? session.signOut)(),
      signOut: () => session.signOut(),
    }),
    [token, restoring, session],
  );
  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>;
}

export function useAuth(): Auth {
  const auth = useContext(AuthContext);
  if (!auth) throw new Error("useAuth must be used inside AuthProvider");
  return auth;
}
