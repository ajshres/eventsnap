import { useTranslation } from "react-i18next";
import { ButtonLink, Heading, Stack, Text } from "@eventsnap/design-system";
import { useMe } from "../api/me";
import s from "./LimitPage.module.css";

export function LimitPage() {
  const { t } = useTranslation();
  const me = useMe();
  const limit = me.data?.entitlements.maxEvents ?? 0;
  const count = me.data?.eventsUsed ?? 0;
  return (
    <div className={s.page}>
      <Stack gap="4">
        <Heading level={1}>{t("limit.title")}</Heading>
        {me.data && <Text>{t("limit.body", { count, limit })}</Text>}
        <div className={s.actions}>
          <ButtonLink to={import.meta.env.VITE_CONTACT_URL} variant="primary">{t("limit.contact")}</ButtonLink>
          <ButtonLink to="/" variant="secondary">{t("limit.manage")}</ButtonLink>
        </div>
        <Text tone="muted" size="sm">
          {t("limit.adminNote")}
        </Text>
      </Stack>
    </div>
  );
}
