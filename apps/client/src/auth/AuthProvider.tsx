import { createContext, useContext, useMemo, useSyncExternalStore, type ReactNode } from "react";
import type { Session } from "./session";

type Auth = { token: string | null; signIn: (token: string) => void; signOut: () => void };

const AuthContext = createContext<Auth | null>(null);

export function AuthProvider({ session, children }: { session: Session; children: ReactNode }) {
  const token = useSyncExternalStore(session.subscribe, session.getToken);
  const value = useMemo<Auth>(
    () => ({ token, signIn: session.signIn, signOut: session.signOut }),
    [token, session],
  );
  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>;
}

export function useAuth(): Auth {
  const auth = useContext(AuthContext);
  if (!auth) throw new Error("useAuth must be used inside AuthProvider");
  return auth;
}
