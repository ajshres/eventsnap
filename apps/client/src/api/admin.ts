import { keepPreviousData, useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { unwrap, type Schemas } from "@eventsnap/api-client";
import { useApi } from "./client";

export const ADMIN_TENANTS_PAGE_SIZE = 25;

export function useAdminTenants({ q, page }: { q: string; page: number }) {
  const api = useApi();
  return useQuery({
    queryKey: ["admin", "tenants", q, page],
    queryFn: async () =>
      unwrap(
        await api.GET("/api/admin/tenants", {
          params: { query: { ...(q ? { q } : {}), page, pageSize: ADMIN_TENANTS_PAGE_SIZE } },
        }),
      ),
    placeholderData: keepPreviousData,
  });
}

export function useAdminTenant(tenantId: string) {
  const api = useApi();
  return useQuery({
    queryKey: ["admin", "tenant", tenantId],
    queryFn: async () =>
      unwrap(await api.GET("/api/admin/tenants/{tenantId}", { params: { path: { tenantId } } })),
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
    onSuccess: () =>
      Promise.all([
        queryClient.invalidateQueries({ queryKey: ["admin", "tenant", tenantId] }),
        queryClient.invalidateQueries({ queryKey: ["admin", "tenants"] }),
      ]),
  });
}
