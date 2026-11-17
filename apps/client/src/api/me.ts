import { useEffect } from "react";
import { useNavigate } from "react-router";
import { useQuery } from "@tanstack/react-query";
import { ApiError, unwrap } from "@eventsnap/api-client";
import { useAuth } from "../auth/AuthProvider";
import { useApi } from "./client";

export function useMe() {
  const api = useApi();
  const { token, signOut, clear } = useAuth();
  const navigate = useNavigate();
  const query = useQuery({
    queryKey: ["me", token],
    queryFn: async () => unwrap(await api.GET("/api/me")),
    enabled: token !== null,
  });
  const unauthenticated = query.error instanceof ApiError && query.error.status === 401;
  useEffect(() => {
    if (unauthenticated) signOut();
  }, [unauthenticated, signOut]);
  const emailRequired = query.error instanceof ApiError && query.error.code === "email_required";
  useEffect(() => {
    if (!emailRequired) return;
    void Promise.resolve(clear()).then(() => navigate("/sign-in", { replace: true, state: { emailRequired: true } }));
  }, [emailRequired, clear, navigate]);
  return query;
}
