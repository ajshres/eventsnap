import { useTranslation } from "react-i18next";
import { Heading, Stack, Text } from "@eventsnap/design-system";
import { useMe } from "../api/me";

// Placeholder until T-061 builds the real dashboard.
export function DashboardPage() {
  const { t } = useTranslation();
  const { data } = useMe();
  return (
    <Stack gap="2">
      <Heading level={1}>{t("dashboard.title")}</Heading>
      {data && <Text tone="muted">{data.user.email}</Text>}
    </Stack>
  );
}
