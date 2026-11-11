import { useEffect } from "react";
import { useQuery } from "@tanstack/react-query";
import { ApiError, unwrap } from "@eventsnap/api-client";
import { useAuth } from "../auth/AuthProvider";
import { useApi } from "./client";

export function useMe() {
  const api = useApi();
  const { token, signOut } = useAuth();
  const query = useQuery({
    queryKey: ["me", token],
    queryFn: async () => unwrap(await api.GET("/api/me")),
    enabled: token !== null,
  });
  const unauthenticated = query.error instanceof ApiError && query.error.status === 401;
  useEffect(() => {
    if (unauthenticated) signOut();
  }, [unauthenticated, signOut]);
  return query;
}
