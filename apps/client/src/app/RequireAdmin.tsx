import type { ReactNode } from "react";
import { Navigate } from "react-router";
import { useMe } from "../api/me";

export function RequireAdmin({ children }: { children: ReactNode }) {
  const { data } = useMe();
  if (!data) return null;
  return data.user.role === "admin" ? <>{children}</> : <Navigate to="/" replace />;
}
