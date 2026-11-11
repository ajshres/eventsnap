import { useTranslation } from "react-i18next";
import { Button, Heading, Stack, Stat, Text } from "@eventsnap/design-system";
import { useMe } from "../api/me";
import { useAuth } from "../auth/AuthProvider";
import s from "./AccountPage.module.css";

export function AccountPage() {
  const { t } = useTranslation();
  const { signOut } = useAuth();
  const { data } = useMe();

  if (!data) return null;

  const e = data.entitlements;
  const mb = (n: number) => t("account.value.mb", { count: n });
  const gb = (n: number) => t("account.value.gb", { count: n });
  const days = (n: number) => t("account.value.days", { count: n });
  const limits = [
    { key: "events", value: e.maxEvents === 0 ? t("account.unlimited") : String(e.maxEvents) },
    { key: "photosPerGuest", value: String(e.photosPerGuest) },
    { key: "videosPerGuest", value: String(e.videosPerGuest) },
    { key: "photoMaxMb", value: mb(e.photoMaxMb) },
    { key: "videoMaxMb", value: mb(e.videoMaxMb) },
    { key: "eventCapGb", value: gb(e.eventCapGb) },
    { key: "retentionDays", value: days(e.retentionDays) },
  ];

  return (
    <div className={s.page}>
      <Stack gap="6">
        <Heading level={1}>{t("account.title")}</Heading>
        <Stack gap="2">
          <Text tone="muted">{t("account.signedInAs")}</Text>
          <Text weight="medium">{data.user.email}</Text>
          <Text>
            {t("account.plan.label")}:{" "}
            {t(`account.plan.${data.tenant.plan}`, { defaultValue: data.tenant.plan })}
          </Text>
        </Stack>
        <Stack gap="3">
          <Heading level={2} size="h4">
            {t("account.limits")}
          </Heading>
          <div className={s.limits}>
            {limits.map((limit) => (
              <Stat key={limit.key} value={limit.value} label={t(`account.limit.${limit.key}`)} />
            ))}
          </div>
        </Stack>
        <div>
          <Button variant="secondary" onClick={signOut}>
            {t("auth.signOut")}
          </Button>
        </div>
      </Stack>
    </div>
  );
}
