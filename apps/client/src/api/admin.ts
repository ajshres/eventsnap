import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { unwrap, type Schemas } from "@eventsnap/api-client";
import { useApi } from "./client";

export function useAdminTenants() {
  const api = useApi();
  return useQuery({
    queryKey: ["admin", "tenants"],
    queryFn: async () => unwrap(await api.GET("/api/admin/tenants")),
  });
}

export function useAdminPlans() {
  const api = useApi();
  return useQuery({
    queryKey: ["admin", "plans"],
    queryFn: async () => unwrap(await api.GET("/api/admin/plans")),
  });
}

export function useUpdateTenantEntitlements(tenantId: string) {
  const api = useApi();
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (body: Schemas["EntitlementsUpdate"]) =>
      unwrap(
        await api.PATCH("/api/admin/tenants/{tenantId}/entitlements", {
          params: { path: { tenantId } },
          body,
        }),
      ),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ["admin", "tenants"] }),
  });
}
