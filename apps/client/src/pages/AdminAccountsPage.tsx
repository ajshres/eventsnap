import { useEffect, useState } from "react";
import { useSearchParams } from "react-router";
import { useTranslation } from "react-i18next";
import { DataTable, FormField, Heading, Pagination, Stack, TextLink } from "@eventsnap/design-system";
import { ADMIN_TENANTS_PAGE_SIZE, useAdminTenants } from "../api/admin";
import s from "./AdminAccountsPage.module.css";

export function AdminAccountsPage() {
  const { t } = useTranslation();
  const [params, setParams] = useSearchParams();
  const q = params.get("q") ?? "";
  const page = Math.max(1, Number(params.get("page")) || 1);
  const [text, setText] = useState(q);
  const { data } = useAdminTenants({ q, page });

  useEffect(() => {
    if (text === q) return;
    const id = setTimeout(() => {
      setParams((prev) => {
        const next = new URLSearchParams(prev);
        if (text) next.set("q", text);
        else next.delete("q");
        next.delete("page");
        return next;
      });
    }, 300);
    return () => clearTimeout(id);
  }, [text, q, setParams]);

  const pageCount = data ? Math.ceil(data.total / ADMIN_TENANTS_PAGE_SIZE) : 0;
  const goToPage = (p: number, replace = false) =>
    setParams(
      (prev) => {
        const next = new URLSearchParams(prev);
        next.set("page", String(p));
        return next;
      },
      { replace },
    );

  useEffect(() => {
    if (data && data.items.length === 0 && data.total > 0 && page > pageCount) goToPage(pageCount, true);
  }, [data, page, pageCount]);

  if (!data) return null;

  const mb = (n: number) => t("account.value.mb", { count: n });
  const columns = [
    { key: "email", header: t("admin.accounts.col.email") },
    { key: "plan", header: t("admin.accounts.col.plan") },
    { key: "events", header: t("admin.accounts.col.events"), align: "end" as const },
    { key: "photos", header: t("admin.accounts.col.photos"), align: "end" as const },
    { key: "videos", header: t("admin.accounts.col.videos"), align: "end" as const },
    { key: "photoSize", header: t("admin.accounts.col.photoSize"), align: "end" as const },
    { key: "videoSize", header: t("admin.accounts.col.videoSize"), align: "end" as const },
  ];
  const rows = data.items.map((tenant) => {
    const e = tenant.entitlements;
    return {
      id: tenant.id,
      cells: {
        email: <TextLink href={`/admin/accounts/${tenant.id}`}>{tenant.ownerEmail}</TextLink>,
        plan: t(`admin.accounts.plan.${tenant.plan}`, { defaultValue: tenant.plan }),
        events: `${tenant.eventsUsed} / ${e.maxEvents === 0 ? t("account.unlimited") : e.maxEvents}`,
        photos: String(e.photosPerGuest),
        videos: String(e.videosPerGuest),
        photoSize: mb(e.photoMaxMb),
        videoSize: mb(e.videoMaxMb),
      },
    };
  });

  return (
    <div className={s.page}>
      <Stack gap="6">
        <Heading level={1}>{t("admin.accounts.title")}</Heading>
        <div className={s.search}>
          <FormField
            type="search"
            label={t("admin.accounts.search.label")}
            value={text}
            onChange={(e) => setText(e.target.value)}
          />
        </div>
        <DataTable
          caption={t("admin.accounts.caption")}
          columns={columns}
          rows={rows}
          emptyText={data.total === 0 && q ? t("admin.accounts.noMatch") : t("admin.accounts.empty")}
        />
        <Pagination
          page={page}
          pageCount={pageCount}
          onPageChange={goToPage}
          labels={{
            nav: t("admin.accounts.pagination.nav"),
            previous: t("admin.accounts.pagination.previous"),
            next: t("admin.accounts.pagination.next"),
            status: t("admin.accounts.pagination.status", { page, pageCount }),
          }}
        />
      </Stack>
    </div>
  );
}
