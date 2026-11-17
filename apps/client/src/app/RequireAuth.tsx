import type { ReactNode } from "react";
import { Navigate } from "react-router";
import { useAuth } from "../auth/AuthProvider";

export function RequireAuth({ children }: { children: ReactNode }) {
  const { token, restoring } = useAuth();
  if (restoring && !token) return null;
  return token ? <>{children}</> : <Navigate to="/sign-in" replace />;
}
