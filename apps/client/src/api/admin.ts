import { useQuery } from "@tanstack/react-query";
import { unwrap } from "@eventsnap/api-client";
import { useApi } from "./client";

export function useAdminTenants() {
  const api = useApi();
  return useQuery({
    queryKey: ["admin", "tenants"],
    queryFn: async () => unwrap(await api.GET("/api/admin/tenants")),
  });
}
