import { useTranslation } from "react-i18next";
import { DataTable, Heading, Stack, TextLink } from "@eventsnap/design-system";
import { useAdminTenants } from "../api/admin";
import s from "./AdminAccountsPage.module.css";

export function AdminAccountsPage() {
  const { t } = useTranslation();
  const { data } = useAdminTenants();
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
  const rows = data.map((tenant) => {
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
        <DataTable
          caption={t("admin.accounts.caption")}
          columns={columns}
          rows={rows}
          emptyText={t("admin.accounts.empty")}
        />
      </Stack>
    </div>
  );
}
